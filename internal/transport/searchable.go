package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"textbook/internal/models"
	"textbook/internal/services"
	"time"
)

const searchableMaxPages = 20

type exportPage struct {
	Source string `json:"source"`
	Raw    string `json:"raw"`
	Clean  string `json:"clean"`
}

func SearchablePDF(s *services.Documents, directory, script string) http.Handler {
	slot := make(chan struct{}, 1)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fail := func(code int, msg string) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(code)
			_ = json.NewEncoder(w).Encode(map[string]string{"message": msg})
		}
		id := r.PathValue("id")
		if validateID(id) != nil {
			fail(http.StatusBadRequest, "Некорректный ID документа.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
		defer cancel()
		state, err := s.GetDocumentStatus(ctx, id)
		if errors.Is(err, models.ErrNotFound) {
			fail(http.StatusNotFound, "Документ не найден.")
			return
		}
		if err != nil {
			fail(http.StatusServiceUnavailable, "Не удалось получить состояние документа.")
			return
		}
		if state.Status != "done" {
			fail(http.StatusConflict, "Дождитесь окончания обработки.")
			return
		}
		if state.PagesTotal > searchableMaxPages || state.PagesTotal < 1 {
			fail(http.StatusUnprocessableEntity, "Экспорт с поиском доступен для документов до 20 страниц.")
			return
		}
		select {
		case slot <- struct{}{}:
			defer func() { <-slot }()
		default:
			fail(http.StatusTooManyRequests, "Другой PDF уже собирается. Повторите чуть позже.")
			return
		}
		pages := make([]exportPage, 0, state.PagesTotal)
		for first := int32(1); first <= state.PagesTotal; first += 8 {
			last := min(first+7, state.PagesTotal)
			batch, err := s.GetDocumentText(ctx, models.PageRange{ID: id, First: first, Last: last})
			if err != nil || len(batch) != int(last-first+1) {
				fail(http.StatusServiceUnavailable, "Не удалось получить текст всех страниц.")
				return
			}
			for i, page := range batch {
				if !page.Cleaned || page.Number != first+int32(i) {
					fail(http.StatusConflict, "Очищенный текст ещё не готов.")
					return
				}
				pages = append(pages, exportPage{Source: page.Source, Raw: page.RawText, Clean: page.CleanText})
			}
		}
		tmp, err := os.MkdirTemp("", "textbook-export-")
		if err != nil {
			fail(http.StatusInternalServerError, "Не удалось начать сборку PDF.")
			return
		}
		defer os.RemoveAll(tmp)
		destination := filepath.Join(tmp, "result.pdf")
		payload, err := json.Marshal(pages)
		if err != nil {
			fail(http.StatusInternalServerError, "Не удалось подготовить текст страниц.")
			return
		}
		cmd := exec.CommandContext(ctx, "python", script, filepath.Join(directory, id+".pdf"), destination)
		var detail bytes.Buffer
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stderr = &detail
		if err = cmd.Run(); err != nil {
			switch {
			case errors.Is(ctx.Err(), context.DeadlineExceeded):
				fail(http.StatusGatewayTimeout, "Сборка PDF заняла слишком много времени.")
			case strings.TrimSpace(detail.String()) == "alignment":
				fail(http.StatusUnprocessableEntity, "Не удалось точно привязать очищенный текст к исходным словам. TXT по-прежнему доступен.")
			case strings.TrimSpace(detail.String()) == "rotation":
				fail(http.StatusUnprocessableEntity, "Поворот страницы в PDF пока не поддерживается.")
			case strings.TrimSpace(detail.String()) == "too_large":
				fail(http.StatusUnprocessableEntity, "Изображения страниц слишком велики для выгрузки.")
			default:
				fail(http.StatusInternalServerError, "Не удалось собрать PDF с поиском.")
			}
			return
		}
		file, err := os.Open(destination)
		if err != nil {
			fail(http.StatusInternalServerError, "Собранный PDF недоступен.")
			return
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil {
			fail(http.StatusInternalServerError, "Собранный PDF недоступен.")
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", "attachment; filename=textbook-"+id[:12]+"-searchable.pdf")
		w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
		w.Header().Set("Cache-Control", "no-store")
		_, _ = io.Copy(w, file)
	})
}
