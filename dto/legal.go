package dto

import (
	"time"

	"enmproperty/backend/models"
)

// LegalPageView adalah isi satu halaman legal siap pakai untuk halaman publik
// maupun editor CMS "Halaman Legal".
//
// Salinan default tidak ikut dikirim karena fitur "Kembalikan ke Default"
// ditangani di server melalui endpoint reset.
type LegalPageView struct {
	Slug          string    `json:"slug"`
	Title         string    `json:"title"`
	ContentHTML   string    `json:"content_html"`
	TitleEN       string    `json:"title_en"`
	ContentHTMLEN string    `json:"content_html_en"`
	UpdatedBy     string    `json:"updated_by,omitempty"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// UpdateLegalPageRequest adalah body PUT /admin/legal-pages/:slug.
//
// Isi HTML dibatasi agar tidak melampaui batas body standar; pembersihan tag
// berbahaya dilakukan di lapisan service.
type UpdateLegalPageRequest struct {
	Title         string `json:"title" validate:"required,max=160"`
	ContentHTML   string `json:"content_html" validate:"max=200000"`
	TitleEN       string `json:"title_en" validate:"max=160"`
	ContentHTMLEN string `json:"content_html_en" validate:"max=200000"`
}

// LegalPageParam adalah parameter path slug halaman legal. Nilainya dibatasi
// pada ketiga slug yang dikelola agar slug liar tidak menyentuh repository.
type LegalPageParam struct {
	Slug string `uri:"slug" validate:"required,oneof=agreement disclaimer privacy-policy"`
}

// NewLegalPageView menyusun tampilan satu halaman legal dari entitas.
func NewLegalPageView(page *models.LegalPage) LegalPageView {
	if page == nil {
		return LegalPageView{}
	}
	return LegalPageView{
		Slug:          page.Slug,
		Title:         page.Title,
		ContentHTML:   page.ContentHTML,
		TitleEN:       page.TitleEN,
		ContentHTMLEN: page.ContentHTMLEN,
		UpdatedBy:     page.UpdatedBy,
		UpdatedAt:     page.UpdatedAt,
	}
}

// NewLegalPageViews menyusun daftar tampilan halaman legal sesuai urutan
// tampil (agreement, disclaimer, privacy-policy).
func NewLegalPageViews(pages map[string]*models.LegalPage) []LegalPageView {
	views := make([]LegalPageView, 0, len(models.LegalSlugs))
	for _, slug := range models.LegalSlugs {
		page, ok := pages[slug]
		if !ok || page == nil {
			continue
		}
		views = append(views, NewLegalPageView(page))
	}
	return views
}
