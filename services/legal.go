package services

import (
	"context"
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"

	"enmproperty/backend/database"
	"enmproperty/backend/dto"
	"enmproperty/backend/models"
	"enmproperty/backend/platform/httpx"
)

// LegalService mengelola isi halaman legal publik (Agreement, Disclaimer, dan
// Privacy Policy) yang disunting lewat CMS "Halaman Legal". Halaman publik
// bersifat baca-saja; hanya admin/superadmin yang boleh mengubah isinya.
type LegalService struct {
	deps Deps
}

// legalPolicy adalah kebijakan pembersih HTML halaman legal: hanya tag teks
// sederhana yang diizinkan sehingga script, iframe, dan atribut on* otomatis
// dibuang.
var legalPolicy = newLegalPolicy()

// legalRelPattern membatasi nilai atribut rel tautan pada kata kunci aman.
var legalRelPattern = regexp.MustCompile(`^(noopener|noreferrer|nofollow)(\s+(noopener|noreferrer|nofollow))*$`)

func newLegalPolicy() *bluemonday.Policy {
	policy := bluemonday.NewPolicy()
	policy.AllowElements("h2", "h3", "h4", "p", "ul", "ol", "li", "strong", "em", "b", "i", "a", "br")
	policy.RequireParseableURLs(true)
	policy.AllowRelativeURLs(true)
	policy.AllowURLSchemes("mailto", "http", "https")
	policy.AllowAttrs("href").OnElements("a")
	policy.AllowAttrs("target").Matching(regexp.MustCompile(`^_blank$`)).OnElements("a")
	policy.AllowAttrs("rel").Matching(legalRelPattern).OnElements("a")
	return policy
}

// sanitizeLegalHTML membersihkan HTML halaman legal agar aman ditampilkan.
// Dipakai saat menyimpan (server sebagai sumber kebenaran) sehingga isi pada
// database maupun halaman publik sudah bersih.
func sanitizeLegalHTML(raw string) string {
	return strings.TrimSpace(legalPolicy.Sanitize(raw))
}

// List mengembalikan seluruh halaman legal yang dikelola sesuai urutan tampil.
func (s *LegalService) List() []dto.LegalPageView {
	pages := make(map[string]*models.LegalPage, len(models.LegalSlugs))
	for _, slug := range models.LegalSlugs {
		page, err := s.deps.Repos.LegalPages.GetBySlug(slug)
		if err != nil || page == nil {
			continue
		}
		pages[slug] = page
	}
	return dto.NewLegalPageViews(pages)
}

// Get mengembalikan satu halaman legal berdasarkan slug.
func (s *LegalService) Get(slug string) (dto.LegalPageView, error) {
	page, err := s.find(slug)
	if err != nil {
		return dto.LegalPageView{}, err
	}
	return dto.NewLegalPageView(page), nil
}

// Update menyimpan judul dan isi satu halaman legal setelah HTML dibersihkan.
func (s *LegalService) Update(ctx context.Context, actorID, slug string, req dto.UpdateLegalPageRequest) (dto.LegalPageView, error) {
	page, err := s.find(slug)
	if err != nil {
		return dto.LegalPageView{}, err
	}

	page.Title = strings.TrimSpace(req.Title)
	page.ContentHTML = sanitizeLegalHTML(req.ContentHTML)
	page.TitleEN = strings.TrimSpace(req.TitleEN)
	page.ContentHTMLEN = sanitizeLegalHTML(req.ContentHTMLEN)
	page.UpdatedBy = actorID
	page.UpdatedAt = timeNow()

	if err := s.deps.Repos.LegalPages.Update(page); err != nil {
		return dto.LegalPageView{}, wrapLegalError(err)
	}

	// Segarkan cache halaman publik agar perubahan langsung terlihat. Kegagalan
	// revalidasi tidak menggagalkan penyimpanan karena isi sudah tersimpan.
	_ = revalidateFrontend(ctx, s.deps, "/"+page.Slug)
	return dto.NewLegalPageView(page), nil
}

// Reset mengembalikan isi halaman legal ke versi bawaan (default_content_html)
// tanpa mengubah judul halaman.
func (s *LegalService) Reset(ctx context.Context, actorID, slug string) (dto.LegalPageView, error) {
	page, err := s.find(slug)
	if err != nil {
		return dto.LegalPageView{}, err
	}

	page.ContentHTML = page.DefaultContentHTML
	page.ContentHTMLEN = page.DefaultContentHTMLEN
	page.UpdatedBy = actorID
	page.UpdatedAt = timeNow()

	if err := s.deps.Repos.LegalPages.Update(page); err != nil {
		return dto.LegalPageView{}, wrapLegalError(err)
	}

	_ = revalidateFrontend(ctx, s.deps, "/"+page.Slug)
	return dto.NewLegalPageView(page), nil
}

// find mengambil halaman legal berdasarkan slug dan menyeragamkan error.
func (s *LegalService) find(slug string) (*models.LegalPage, error) {
	page, err := s.deps.Repos.LegalPages.GetBySlug(strings.TrimSpace(slug))
	if err != nil {
		return nil, wrapLegalError(err)
	}
	return page, nil
}

// wrapLegalError memetakan error repository ke respons HTTP yang sesuai.
func wrapLegalError(err error) error {
	if database.IsNotFound(err) {
		return httpx.NotFound("Halaman legal tidak ditemukan")
	}
	return httpx.Internal(err)
}
