package storage

import (
	"context"
	"database/sql"
	"errors"

	"textbook/internal/models"
)

type Documents struct{ DB *sql.DB }

func (d Documents) Add(ctx context.Context, id, path string, total int32, forceOCR bool) error {
	_, err := d.DB.ExecContext(ctx, "INSERT INTO documents(id,sha256,path,pages_total,force_ocr) VALUES ($1,$1,$2,$3,$4) ON CONFLICT (sha256) DO NOTHING", id, path, total, forceOCR)
	return err
}
func (d Documents) Status(ctx context.Context, id string) (models.DocumentStatus, error) {
	var s models.DocumentStatus
	err := d.DB.QueryRowContext(ctx, "SELECT status,pages_ready,pages_total,error FROM documents WHERE id=$1", id).Scan(&s.Status, &s.PagesReady, &s.PagesTotal, &s.Error)
	if errors.Is(err, sql.ErrNoRows) {
		return s, models.ErrNotFound
	}
	return s, err
}
func (d Documents) Next(ctx context.Context) (models.Event, bool, error) {
	e := models.Event{Kind: models.DocumentUploaded}
	err := d.DB.QueryRowContext(ctx, "SELECT id,path,pages_total,force_ocr FROM documents WHERE NOT dispatched ORDER BY created_at,id LIMIT 1").Scan(&e.ID, &e.Path, &e.Total, &e.ForceOCR)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Event{}, false, nil
	}
	return e, err == nil, err
}
func (d Documents) Sent(ctx context.Context, id string) error {
	_, err := d.DB.ExecContext(ctx, "UPDATE documents SET dispatched=true WHERE id=$1", id)
	return err
}
func (d Documents) UpdateProgress(ctx context.Context, id string, progress models.DocumentStatus) error {
	_, err := d.DB.ExecContext(ctx, `UPDATE documents SET status=CASE WHEN status='cleaning' AND $2='recognizing' THEN status ELSE $2 END,
 pages_ready=GREATEST(pages_ready,LEAST($3,pages_total)),error=$4 WHERE id=$1 AND status NOT IN ('done','failed')`, id, progress.Status, progress.PagesReady, progress.Error)
	return err
}

type Pages struct{ DB *sql.DB }

func (p Pages) Save(ctx context.Context, id string, page models.Page) error {
	_, err := p.DB.ExecContext(ctx, "INSERT INTO pages(document_id,page_no,source,raw_text) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING", id, page.Number, page.Source, page.RawText)
	return err
}
func (p Pages) List(ctx context.Context, id string, first, last int32) ([]models.Page, error) {
	rows, err := p.DB.QueryContext(ctx, `SELECT page_no,source,raw_text,COALESCE(clean_text,''),clean_text IS NOT NULL FROM pages WHERE document_id=$1 AND page_no BETWEEN $2 AND $3 ORDER BY page_no`, id, first, last)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var pages []models.Page
	for rows.Next() {
		var page models.Page
		if err := rows.Scan(&page.Number, &page.Source, &page.RawText, &page.CleanText, &page.Cleaned); err != nil {
			return nil, err
		}
		pages = append(pages, page)
	}
	return pages, rows.Err()
}
func (p Pages) Finish(ctx context.Context, id string, clean map[int32]string) error {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for page, text := range clean {
		result, err := tx.ExecContext(ctx, "UPDATE pages SET clean_text=$3 WHERE document_id=$1 AND page_no=$2", id, page, text)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return errors.New("page disappeared during cleanup")
		}
	}
	return tx.Commit()
}
