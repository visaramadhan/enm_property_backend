package database

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"enmproperty/backend/models"
)

const legalColumns = `slug, title, content_html, default_content_html, title_en, content_html_en, default_content_html_en, updated_by, updated_at`

type postgresLegalRepository struct{ pool pgxPool }

// scanLegal membaca satu baris halaman legal dari hasil query.
func scanLegal(row pgx.Row) (*models.LegalPage, error) {
	var page models.LegalPage
	if err := row.Scan(
		&page.Slug,
		&page.Title,
		&page.ContentHTML,
		&page.DefaultContentHTML,
		&page.TitleEN,
		&page.ContentHTMLEN,
		&page.DefaultContentHTMLEN,
		&page.UpdatedBy,
		&page.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return &page, nil
}

func (r *postgresLegalRepository) All() []*models.LegalPage {
	ctx := context.Background()
	rows, err := r.pool.Query(ctx, `SELECT `+legalColumns+` FROM legal_pages ORDER BY slug ASC`)
	if err != nil {
		return []*models.LegalPage{}
	}
	defer rows.Close()

	items := make([]*models.LegalPage, 0)
	for rows.Next() {
		item, err := scanLegal(rows)
		if err != nil {
			return []*models.LegalPage{}
		}
		items = append(items, item)
	}
	return items
}

func (r *postgresLegalRepository) GetBySlug(slug string) (*models.LegalPage, error) {
	ctx := context.Background()
	item, err := scanLegal(r.pool.QueryRow(ctx, `SELECT `+legalColumns+` FROM legal_pages WHERE slug = $1`, slug))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return item, nil
}

// Create menyisipkan halaman baru tanpa menimpa yang sudah ada (idempoten).
func (r *postgresLegalRepository) Create(page *models.LegalPage) error {
	ctx := context.Background()
	const query = `INSERT INTO legal_pages (` + legalColumns + `)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (slug) DO NOTHING`
	_, err := r.pool.Exec(ctx, query,
		page.Slug,
		page.Title,
		page.ContentHTML,
		page.DefaultContentHTML,
		page.TitleEN,
		page.ContentHTMLEN,
		page.DefaultContentHTMLEN,
		page.UpdatedBy,
		page.UpdatedAt,
	)
	return err
}

// Update menyimpan perubahan judul/isi halaman tanpa mengubah salinan default.
func (r *postgresLegalRepository) Update(page *models.LegalPage) error {
	ctx := context.Background()
	const query = `UPDATE legal_pages SET
			title = $2,
			content_html = $3,
			title_en = $4,
			content_html_en = $5,
			updated_by = $6,
			updated_at = $7
		WHERE slug = $1`
	tag, err := r.pool.Exec(ctx, query,
		page.Slug,
		page.Title,
		page.ContentHTML,
		page.TitleEN,
		page.ContentHTMLEN,
		page.UpdatedBy,
		page.UpdatedAt,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
