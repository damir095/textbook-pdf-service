package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"textbook/internal/models"
)

type DocumentStore interface {
	Add(context.Context, string, string, int32, bool) error
	Status(context.Context, string) (models.DocumentStatus, error)
	Next(context.Context) (models.Event, bool, error)
	Sent(context.Context, string) error
	UpdateProgress(context.Context, string, models.DocumentStatus) error
}

type DocumentFiles interface {
	Save(context.Context, string, []byte) (string, int32, error)
	Read(context.Context, string) ([]byte, error)
}

type PageCache interface {
	Get(context.Context, string, int32) *models.Page
	Put(context.Context, string, models.Page)
}

type Documents struct {
	Store     DocumentStore
	Files     DocumentFiles
	Cache     PageCache
	ReadPages func(context.Context, models.PageRange) ([]models.Page, error)
	Bus       Publisher
}

func (s *Documents) UploadDocument(ctx context.Context, pdf []byte, forceOCR bool) (string, error) {
	h := sha256.New()
	if forceOCR {
		// Use a separate job ID while preserving IDs for existing automatic jobs.
		_, _ = h.Write([]byte("forced-ocr\x00"))
	}
	_, _ = h.Write(pdf)
	id := hex.EncodeToString(h.Sum(nil))
	if _, err := s.Store.Status(ctx, id); err == nil {
		return id, nil
	} else if !errors.Is(err, models.ErrNotFound) {
		return "", fmt.Errorf("%w: %w", models.ErrUnavailable, err)
	}
	path, total, err := s.Files.Save(ctx, id, pdf)
	if err != nil {
		return "", err
	}
	if err = s.Store.Add(ctx, id, path, total, forceOCR); err != nil {
		return "", fmt.Errorf("%w: %w", models.ErrUnavailable, err)
	}
	return id, nil
}

func (s *Documents) GetDocumentStatus(ctx context.Context, id string) (models.DocumentStatus, error) {
	result, err := s.Store.Status(ctx, id)
	if err != nil && !errors.Is(err, models.ErrNotFound) {
		return result, fmt.Errorf("%w: %w", models.ErrUnavailable, err)
	}
	return result, err
}

func (s *Documents) GetDocumentFile(ctx context.Context, id string) ([]byte, error) {
	if _, err := s.GetDocumentStatus(ctx, id); err != nil {
		return nil, err
	}
	data, err := s.Files.Read(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", models.ErrUnavailable, err)
	}
	return data, nil
}

func (s *Documents) GetDocumentText(ctx context.Context, q models.PageRange) ([]models.Page, error) {
	state, err := s.GetDocumentStatus(ctx, q.ID)
	if err != nil {
		return nil, err
	}
	if q.Last > state.PagesTotal {
		return nil, models.ErrPageOutOfRange
	}
	hits := make([]models.Page, 0)
	for n := q.First; ; n++ {
		p := s.Cache.Get(ctx, q.ID, n)
		if p == nil {
			break
		}
		hits = append(hits, *p)
		if n == q.Last {
			return hits, nil
		}
	}
	result, err := s.ReadPages(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", models.ErrUnavailable, err)
	}
	for _, p := range result {
		if p.Cleaned {
			s.Cache.Put(ctx, q.ID, p)
		}
	}
	return result, nil
}

func (s *Documents) Dispatch(ctx context.Context) error {
	event, exists, err := s.Store.Next(ctx)
	if err != nil || !exists {
		return err
	}
	if err = s.Bus.Send(ctx, event); err != nil {
		return err
	}
	return s.Store.Sent(ctx, event.ID)
}

func (s *Documents) TrackProgress(ctx context.Context, event models.Event) error {
	state, ready := event.Progress()
	if state == "" {
		return nil
	}
	progress := models.DocumentStatus{Status: state, PagesReady: ready, Error: event.Error}
	return s.Store.UpdateProgress(ctx, event.ID, progress)
}
