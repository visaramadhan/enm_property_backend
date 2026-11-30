package models

import "time"

// Slug halaman legal publik yang dikelola lewat CMS "Halaman Legal".
const (
	LegalSlugAgreement     = "agreement"
	LegalSlugDisclaimer    = "disclaimer"
	LegalSlugPrivacyPolicy = "privacy-policy"
)

// LegalSlugs adalah daftar slug halaman legal yang dikelola (urutan tampil).
var LegalSlugs = []string{LegalSlugAgreement, LegalSlugDisclaimer, LegalSlugPrivacyPolicy}

// LegalPage menyimpan isi satu halaman legal (Agreement, Disclaimer, atau
// Privacy Policy) beserta salinan awal untuk fitur "Kembalikan ke Default".
//
// `ContentHTML` menyimpan HTML sederhana yang sudah dibersihkan; kolom `*_en`
// menyimpan varian bahasa Inggris.
type LegalPage struct {
	Slug                 string    `json:"slug"`
	Title                string    `json:"title"`
	ContentHTML          string    `json:"content_html"`
	DefaultContentHTML   string    `json:"default_content_html"`
	TitleEN              string    `json:"title_en"`
	ContentHTMLEN        string    `json:"content_html_en"`
	DefaultContentHTMLEN string    `json:"default_content_html_en"`
	UpdatedBy            string    `json:"updated_by,omitempty"`
	UpdatedAt            time.Time `json:"updated_at"`
}
