package services

import (
	"context"
	"fmt"

	"textbook/internal/models"
)

type PageStore interface {
	Save(context.Context, string, models.Page) error
	List(context.Context, string, int32, int32) ([]models.Page, error)
	Finish(context.Context, string, map[int32]string) error
}

type Publisher interface {
	Send(context.Context, models.Event) error
}

type Cleaning struct {
	Store PageStore
	Bus   Publisher
}

func (s *Cleaning) Handle(ctx context.Context, e models.Event) error {
	switch e.Kind {
	case models.PageRecognized:
		return s.Store.Save(ctx, e.ID, models.Page{Number: e.Page, Source: e.Source, RawText: e.Text})
	case models.DocumentRecognized:
		pages, err := s.Store.List(ctx, e.ID, 1, e.Total)
		if err != nil {
			return err
		}
		if e.Total < 1 || len(pages) != int(e.Total) {
			return s.Bus.Send(ctx, models.Event{ID: e.ID, Kind: models.DocumentFailed, Error: fmt.Sprintf("ожидалось страниц: %d, получено: %d", e.Total, len(pages))})
		}
		texts := make([]string, len(pages))
		for i, p := range pages {
			texts[i] = p.RawText
		}
		profile := Learn(texts)
		clean := map[int32]string{}
		for _, p := range pages {
			if !p.Cleaned {
				clean[p.Number] = profile.Clean(p.RawText)
			}
		}
		if len(clean) > 0 {
			if err = s.Store.Finish(ctx, e.ID, clean); err != nil {
				return err
			}
		}
		return s.Bus.Send(ctx, models.Event{Kind: models.DocumentCleaned, ID: e.ID, Total: e.Total})
	}
	return nil
}

func (s *Cleaning) GetPages(ctx context.Context, q models.PageRange) ([]models.Page, error) {
	pages, err := s.Store.List(ctx, q.ID, q.First, q.Last)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", models.ErrUnavailable, err)
	}
	return pages, nil
}
