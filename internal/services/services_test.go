package services

import (
	"context"
	"errors"
	"strings"
	"testing"

	"textbook/internal/models"
)

type testStore struct {
	meta         map[string]models.DocumentStatus
	pending      models.Event
	sent         bool
	lastProgress models.DocumentStatus
}

func (s *testStore) Add(_ context.Context, id, path string, total int32, forceOCR bool) error {
	s.meta[id] = models.DocumentStatus{Status: "uploaded", PagesTotal: total}
	s.pending = models.Event{ID: id, Path: path, Total: total, Kind: models.DocumentUploaded}
	return nil
}

func (s *testStore) Status(_ context.Context, id string) (models.DocumentStatus, error) {
	if item, ok := s.meta[id]; ok {
		return item, nil
	}
	return models.DocumentStatus{}, models.ErrNotFound
}

func (s *testStore) Next(context.Context) (models.Event, bool, error) {
	return s.pending, s.pending.ID != "" && !s.sent, nil
}

func (s *testStore) Sent(context.Context, string) error { s.sent = true; return nil }

func (s *testStore) UpdateProgress(_ context.Context, _ string, value models.DocumentStatus) error {
	s.lastProgress = value
	return nil
}

type testFiles struct {
	data  []byte
	saves int
	err   error
}

func (f *testFiles) Save(_ context.Context, id string, data []byte) (string, int32, error) {
	f.data = data
	f.saves++
	return id + ".pdf", 2, f.err
}

func (f *testFiles) Read(_ context.Context, _ string) ([]byte, error) {
	return f.data, f.err
}

type testCache map[int32]models.Page

func (c testCache) Get(_ context.Context, _ string, n int32) *models.Page {
	page, exists := c[n]
	if !exists {
		return nil
	}
	return &page
}

func (c testCache) Put(_ context.Context, _ string, page models.Page) { c[page.Number] = page }

type sink struct {
	kind string
	err  error
}

func (s *sink) Send(_ context.Context, event models.Event) error {
	s.kind = event.Kind
	return s.err
}

func TestLifecycle(t *testing.T) {
	ctx := context.Background()
	store := &testStore{meta: map[string]models.DocumentStatus{}}
	files, bus, cache := &testFiles{}, &sink{}, testCache{}
	reads := 0
	service := &Documents{
		Store: store, Cache: cache, Bus: bus, Files: files,
		ReadPages: func(context.Context, models.PageRange) ([]models.Page, error) {
			reads++
			return []models.Page{{Number: 1, Cleaned: true}, {Number: 2}}, nil
		},
	}
	req := []byte("%PDF-local fixture")
	id, err := service.UploadDocument(ctx, req, false)
	if err != nil {
		t.Fatal(err)
	}
	again, err := service.UploadDocument(ctx, req, false)
	if err != nil || again != id || files.saves != 1 {
		t.Fatal(again, files.saves, err)
	}
	file, err := service.GetDocumentFile(ctx, id)
	if err != nil || string(file) != string(req) {
		t.Fatal(file, err)
	}
	if err := service.Dispatch(ctx); err != nil || !store.sent || bus.kind != models.DocumentUploaded {
		t.Fatal(err, bus)
	}
	if err := service.Dispatch(ctx); err != nil {
		t.Fatal(err)
	}
	_, err = service.GetDocumentText(ctx, models.PageRange{ID: id, First: 1, Last: 2})
	if _, cached := cache[2]; err != nil || cached {
		t.Fatal(cache, err)
	}
	got, err := service.GetDocumentText(ctx, models.PageRange{ID: id, First: 1, Last: 1})
	if err != nil || !got[0].Cleaned || reads != 1 {
		t.Fatal(got, reads, err)
	}
	_, err = service.GetDocumentText(ctx, models.PageRange{ID: id, First: 2, Last: 3})
	if !errors.Is(err, models.ErrPageOutOfRange) {
		t.Fatal(err)
	}
	if err := service.TrackProgress(ctx, models.Event{ID: id, Kind: models.DocumentCleaned, Total: 2}); err != nil {
		t.Fatal(err)
	}
	if store.lastProgress.Status != "done" || store.lastProgress.PagesReady != 2 {
		t.Fatal(store.lastProgress)
	}
}

func TestRejectAndRetry(t *testing.T) {
	ctx := context.Background()
	bus := &sink{err: errors.New("offline")}
	store := &testStore{pending: models.Event{ID: "stored"}}
	service := &Documents{Store: store, Bus: bus, Files: &testFiles{err: models.ErrInvalidPDF}}
	if _, err := service.UploadDocument(ctx, []byte("%PDF-bad"), false); !errors.Is(err, models.ErrInvalidPDF) {
		t.Fatal(err)
	}
	if err := service.Dispatch(ctx); err == nil || store.sent {
		t.Fatal("failed dispatch marked as sent")
	}
	if _, err := service.GetDocumentFile(ctx, strings.Repeat("a", 64)); !errors.Is(err, models.ErrNotFound) {
		t.Fatal(err)
	}
}

type pageMemory struct {
	pages   []models.Page
	written int
}

func (m *pageMemory) Save(_ context.Context, _ string, page models.Page) error {
	for _, p := range m.pages {
		if p.Number == page.Number {
			return nil
		}
	}
	m.pages = append(m.pages, page)
	return nil
}

func (m *pageMemory) List(context.Context, string, int32, int32) ([]models.Page, error) {
	return m.pages, nil
}

func (m *pageMemory) Finish(_ context.Context, _ string, values map[int32]string) error {
	for i := range m.pages {
		if v, ok := values[m.pages[i].Number]; ok {
			m.pages[i].CleanText = v
			m.pages[i].Cleaned = true
			m.written++
		}
	}
	return nil
}

func TestBookProfileAndRepeatedDelivery(t *testing.T) {
	ctx := context.Background()
	pages := &pageMemory{}
	bus := &sink{}
	s := &Cleaning{Store: pages, Bus: bus}
	id := strings.Repeat("a", 64)
	e := models.Event{ID: id, Kind: models.PageRecognized, Page: 1, Text: "cлово\r\nя\u00adзык\u00a0X"}
	for _, ev := range []models.Event{e, e, {ID: id, Kind: models.PageRecognized, Page: 2, Text: "Слово"}} {
		if err := s.Handle(ctx, ev); err != nil {
			t.Fatal(err)
		}
	}
	done := models.Event{ID: id, Kind: models.DocumentRecognized, Total: 2}
	if err := s.Handle(ctx, done); err != nil {
		t.Fatal(err)
	}
	if err := s.Handle(ctx, done); err != nil {
		t.Fatal(err)
	}
	if bus.kind != models.DocumentCleaned || pages.written != 2 || pages.pages[0].CleanText != "слово\nязык X" {
		t.Fatal(pages.pages, bus)
	}
	got, err := s.GetPages(ctx, models.PageRange{ID: id, First: 1, Last: 2})
	if err != nil || len(got) != 2 {
		t.Fatal(got, err)
	}
	done.Total = 3
	if err := s.Handle(ctx, done); err != nil || bus.kind != models.DocumentFailed {
		t.Fatal(bus, err)
	}
}
