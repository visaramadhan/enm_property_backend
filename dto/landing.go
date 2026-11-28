package dto

import (
	"encoding/json"
	"strings"
	"time"

	"enmproperty/backend/models"
)

// LandingContentView adalah konten landing page siap pakai untuk halaman
// publik maupun editor CMS (admin, superadmin, dan owner mode baca).
type LandingContentView struct {
	HeroTitle       string   `json:"hero_title"`
	HeroSubtitle    string   `json:"hero_subtitle"`
	HeroCTAText     string   `json:"hero_cta_text"`
	HeroImageURL    string   `json:"hero_image_url"`
	HeroImages      []string `json:"hero_images"`
	MetaTitle       string   `json:"meta_title"`
	MetaDescription string   `json:"meta_description"`
	MetaOGImage     string   `json:"meta_og_image"`
	HighlightAreas  []string `json:"highlight_areas"`
	CTATitle        string   `json:"cta_title"`
	CTADescription  string   `json:"cta_description"`

	KeunggulanTitle    string           `json:"keunggulan_title"`
	KeunggulanSubtitle string           `json:"keunggulan_subtitle"`
	PropertiTitle      string           `json:"properti_title"`
	PropertiSubtitle   string           `json:"properti_subtitle"`
	PaketTitle         string           `json:"paket_title"`
	PaketSubtitle      string           `json:"paket_subtitle"`
	PanduanTitle       string           `json:"panduan_title"`
	PanduanSubtitle    string           `json:"panduan_subtitle"`
	FAQTitle           string           `json:"faq_title"`
	FAQSubtitle        string           `json:"faq_subtitle"`
	FAQItems           []LandingFAQItem `json:"faq_items"`

	// Identitas kaki halaman (footer).
	FooterBrandInitial string              `json:"footer_brand_initial"`
	FooterBrandName    string              `json:"footer_brand_name"`
	FooterDescription  string              `json:"footer_description"`
	FooterCopyright    string              `json:"footer_copyright"`
	FooterLinks        []LandingFooterLink `json:"footer_links"`
	// Kontak dan tautan media sosial footer.
	FooterAddress   string `json:"footer_address"`
	FooterPhone     string `json:"footer_phone"`
	FooterEmail     string `json:"footer_email"`
	FooterHours     string `json:"footer_hours"`
	FooterInstagram string `json:"footer_instagram"`
	FooterTiktok    string `json:"footer_tiktok"`
	FooterLinkedin  string `json:"footer_linkedin"`

	// Varian bahasa Inggris (khusus halaman landing /en). Nilai kosong berarti
	// tampilan Inggris memakai teks bawaan komponen.
	HeroTitleEN       string `json:"hero_title_en"`
	HeroSubtitleEN    string `json:"hero_subtitle_en"`
	HeroCTATextEN     string `json:"hero_cta_text_en"`
	MetaTitleEN       string `json:"meta_title_en"`
	MetaDescriptionEN string `json:"meta_description_en"`
	CTATitleEN        string `json:"cta_title_en"`
	CTADescriptionEN  string `json:"cta_description_en"`

	KeunggulanTitleEN    string           `json:"keunggulan_title_en"`
	KeunggulanSubtitleEN string           `json:"keunggulan_subtitle_en"`
	PropertiTitleEN      string           `json:"properti_title_en"`
	PropertiSubtitleEN   string           `json:"properti_subtitle_en"`
	PaketTitleEN         string           `json:"paket_title_en"`
	PaketSubtitleEN      string           `json:"paket_subtitle_en"`
	PanduanTitleEN       string           `json:"panduan_title_en"`
	PanduanSubtitleEN    string           `json:"panduan_subtitle_en"`
	FAQTitleEN           string           `json:"faq_title_en"`
	FAQSubtitleEN        string           `json:"faq_subtitle_en"`
	FAQItemsEN           []LandingFAQItem `json:"faq_items_en"`

	// Varian Inggris teks footer (nama/inisial brand tidak diterjemahkan).
	FooterDescriptionEN string              `json:"footer_description_en"`
	FooterCopyrightEN   string              `json:"footer_copyright_en"`
	FooterLinksEN       []LandingFooterLink `json:"footer_links_en"`
	// Varian Inggris alamat dan jam operasional footer.
	FooterAddressEN string `json:"footer_address_en"`
	FooterHoursEN   string `json:"footer_hours_en"`

	UpdatedAt time.Time `json:"updated_at"`
}

// LandingFAQItem adalah satu pasangan pertanyaan-jawaban pada bagian FAQ
// landing page. Daftarnya disimpan sebagai JSON di kolom kunci-nilai sehingga
// urutan dan pasangannya tetap terjaga.
type LandingFAQItem struct {
	Tanya string `json:"tanya" validate:"required,max=200"`
	Jawab string `json:"jawab" validate:"required,max=1000"`
}

// LandingFooterLink adalah satu tautan navigasi pada kaki halaman landing.
// Disimpan sebagai JSON sehingga urutan dan pasangan label-href tetap terjaga.
type LandingFooterLink struct {
	Label string `json:"label" validate:"required,max=40"`
	Href  string `json:"href" validate:"required,max=300"`
}

// UpdateLandingRequest adalah body PUT /admin/landing.
//
// Batas panjang mengikuti aturan SEO: meta_title 50-60 karakter,
// meta_description 120-160 karakter, hero_title maksimal 70 karakter,
// dan highlight_areas berisi 4-6 area prioritas.
type UpdateLandingRequest struct {
	HeroTitle       string   `json:"hero_title" validate:"required,max=70"`
	HeroSubtitle    string   `json:"hero_subtitle" validate:"max=300"`
	HeroCTAText     string   `json:"hero_cta_text" validate:"max=40"`
	HeroImageURL    string   `json:"hero_image_url" validate:"max=500"`
	HeroImages      []string `json:"hero_images" validate:"max=4,dive,max=500"`
	MetaTitle       string   `json:"meta_title" validate:"required,min=50,max=60"`
	MetaDescription string   `json:"meta_description" validate:"required,min=120,max=160"`
	MetaOGImage     string   `json:"meta_og_image" validate:"max=500"`
	HighlightAreas  []string `json:"highlight_areas" validate:"required,min=4,max=6,dive,max=60"`
	CTATitle        string   `json:"cta_title" validate:"max=70"`
	CTADescription  string   `json:"cta_description" validate:"max=200"`

	KeunggulanTitle    string           `json:"keunggulan_title" validate:"max=70"`
	KeunggulanSubtitle string           `json:"keunggulan_subtitle" validate:"max=200"`
	PropertiTitle      string           `json:"properti_title" validate:"max=70"`
	PropertiSubtitle   string           `json:"properti_subtitle" validate:"max=200"`
	PaketTitle         string           `json:"paket_title" validate:"max=70"`
	PaketSubtitle      string           `json:"paket_subtitle" validate:"max=200"`
	PanduanTitle       string           `json:"panduan_title" validate:"max=70"`
	PanduanSubtitle    string           `json:"panduan_subtitle" validate:"max=200"`
	FAQTitle           string           `json:"faq_title" validate:"max=70"`
	FAQSubtitle        string           `json:"faq_subtitle" validate:"max=200"`
	FAQItems           []LandingFAQItem `json:"faq_items" validate:"max=12,dive"`

	// Identitas kaki halaman (footer). Semua opsional; nilai kosong berarti
	// halaman memakai teks bawaan komponen.
	FooterBrandInitial string              `json:"footer_brand_initial" validate:"max=8"`
	FooterBrandName    string              `json:"footer_brand_name" validate:"max=60"`
	FooterDescription  string              `json:"footer_description" validate:"max=300"`
	FooterCopyright    string              `json:"footer_copyright" validate:"max=200"`
	FooterLinks        []LandingFooterLink `json:"footer_links" validate:"max=8,dive"`
	// Kontak dan tautan media sosial footer.
	FooterAddress   string `json:"footer_address" validate:"max=300"`
	FooterPhone     string `json:"footer_phone" validate:"max=40"`
	FooterEmail     string `json:"footer_email" validate:"max=120"`
	FooterHours     string `json:"footer_hours" validate:"max=120"`
	FooterInstagram string `json:"footer_instagram" validate:"max=200"`
	FooterTiktok    string `json:"footer_tiktok" validate:"max=200"`
	FooterLinkedin  string `json:"footer_linkedin" validate:"max=200"`

	// Varian bahasa Inggris bersifat opsional (tanpa `required`) agar admin
	// tetap dapat menyimpan walau terjemahan belum lengkap.
	HeroTitleEN       string `json:"hero_title_en" validate:"max=70"`
	HeroSubtitleEN    string `json:"hero_subtitle_en" validate:"max=300"`
	HeroCTATextEN     string `json:"hero_cta_text_en" validate:"max=40"`
	MetaTitleEN       string `json:"meta_title_en" validate:"max=60"`
	MetaDescriptionEN string `json:"meta_description_en" validate:"max=160"`
	CTATitleEN        string `json:"cta_title_en" validate:"max=70"`
	CTADescriptionEN  string `json:"cta_description_en" validate:"max=200"`

	KeunggulanTitleEN    string           `json:"keunggulan_title_en" validate:"max=70"`
	KeunggulanSubtitleEN string           `json:"keunggulan_subtitle_en" validate:"max=200"`
	PropertiTitleEN      string           `json:"properti_title_en" validate:"max=70"`
	PropertiSubtitleEN   string           `json:"properti_subtitle_en" validate:"max=200"`
	PaketTitleEN         string           `json:"paket_title_en" validate:"max=70"`
	PaketSubtitleEN      string           `json:"paket_subtitle_en" validate:"max=200"`
	PanduanTitleEN       string           `json:"panduan_title_en" validate:"max=70"`
	PanduanSubtitleEN    string           `json:"panduan_subtitle_en" validate:"max=200"`
	FAQTitleEN           string           `json:"faq_title_en" validate:"max=70"`
	FAQSubtitleEN        string           `json:"faq_subtitle_en" validate:"max=200"`
	FAQItemsEN           []LandingFAQItem `json:"faq_items_en" validate:"max=12,dive"`

	// Varian Inggris teks footer (nama/inisial brand bersifat tetap).
	FooterDescriptionEN string              `json:"footer_description_en" validate:"max=300"`
	FooterCopyrightEN   string              `json:"footer_copyright_en" validate:"max=200"`
	FooterLinksEN       []LandingFooterLink `json:"footer_links_en" validate:"max=8,dive"`
	// Varian Inggris alamat dan jam operasional footer.
	FooterAddressEN string `json:"footer_address_en" validate:"max=300"`
	FooterHoursEN   string `json:"footer_hours_en" validate:"max=120"`
}

// LandingImageParam adalah parameter path jenis gambar landing yang diunggah.
type LandingImageParam struct {
	Kind string `uri:"kind" validate:"required,oneof=hero og"`
}

// LandingImageResponse adalah hasil unggah gambar landing setelah dikonversi.
type LandingImageResponse struct {
	URL       string `json:"url"`
	Kind      string `json:"kind"`
	MimeType  string `json:"mime_type"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	SizeBytes int64  `json:"size_bytes"`
}

// LandingPublishResponse adalah hasil pemanggilan webhook revalidasi ISR.
type LandingPublishResponse struct {
	Message     string `json:"message"`
	Revalidated bool   `json:"revalidated"`
}

// NewLandingContentView menyusun tampilan konten landing dari daftar
// pasangan kunci-nilai. Kunci yang belum pernah diisi memakai nilai kosong.
func NewLandingContentView(items []*models.LandingContent) LandingContentView {
	values := make(map[string]string, len(items))
	var updatedAt time.Time
	for _, item := range items {
		if item == nil {
			continue
		}
		values[item.Key] = item.Value
		if item.UpdatedAt.After(updatedAt) {
			updatedAt = item.UpdatedAt
		}
	}

	return LandingContentView{
		HeroTitle:       values[models.LandingHeroTitle],
		HeroSubtitle:    values[models.LandingHeroSubtitle],
		HeroCTAText:     values[models.LandingHeroCTAText],
		HeroImageURL:    values[models.LandingHeroImageURL],
		HeroImages:      DecodeStringList(values[models.LandingHeroImages]),
		MetaTitle:       values[models.LandingMetaTitle],
		MetaDescription: values[models.LandingMetaDescription],
		MetaOGImage:     values[models.LandingMetaOGImage],
		HighlightAreas:  DecodeStringList(values[models.LandingHighlightAreas]),
		CTATitle:        values[models.LandingCTATitle],
		CTADescription:  values[models.LandingCTADescription],

		KeunggulanTitle:    values[models.LandingKeunggulanTitle],
		KeunggulanSubtitle: values[models.LandingKeunggulanSubtitle],
		PropertiTitle:      values[models.LandingPropertiTitle],
		PropertiSubtitle:   values[models.LandingPropertiSubtitle],
		PaketTitle:         values[models.LandingPaketTitle],
		PaketSubtitle:      values[models.LandingPaketSubtitle],
		PanduanTitle:       values[models.LandingPanduanTitle],
		PanduanSubtitle:    values[models.LandingPanduanSubtitle],
		FAQTitle:           values[models.LandingFAQTitle],
		FAQSubtitle:        values[models.LandingFAQSubtitle],
		FAQItems:           DecodeFAQItems(values[models.LandingFAQItems]),

		FooterBrandInitial: values[models.LandingFooterBrandInitial],
		FooterBrandName:    values[models.LandingFooterBrandName],
		FooterDescription:  values[models.LandingFooterDescription],
		FooterCopyright:    values[models.LandingFooterCopyright],
		FooterLinks:        DecodeFooterLinks(values[models.LandingFooterLinks]),
		FooterAddress:      values[models.LandingFooterAddress],
		FooterPhone:        values[models.LandingFooterPhone],
		FooterEmail:        values[models.LandingFooterEmail],
		FooterHours:        values[models.LandingFooterHours],
		FooterInstagram:    values[models.LandingFooterInstagram],
		FooterTiktok:       values[models.LandingFooterTiktok],
		FooterLinkedin:     values[models.LandingFooterLinkedin],

		HeroTitleEN:       values[models.LandingHeroTitleEN],
		HeroSubtitleEN:    values[models.LandingHeroSubtitleEN],
		HeroCTATextEN:     values[models.LandingHeroCTATextEN],
		MetaTitleEN:       values[models.LandingMetaTitleEN],
		MetaDescriptionEN: values[models.LandingMetaDescriptionEN],
		CTATitleEN:        values[models.LandingCTATitleEN],
		CTADescriptionEN:  values[models.LandingCTADescriptionEN],

		KeunggulanTitleEN:    values[models.LandingKeunggulanTitleEN],
		KeunggulanSubtitleEN: values[models.LandingKeunggulanSubtitleEN],
		PropertiTitleEN:      values[models.LandingPropertiTitleEN],
		PropertiSubtitleEN:   values[models.LandingPropertiSubtitleEN],
		PaketTitleEN:         values[models.LandingPaketTitleEN],
		PaketSubtitleEN:      values[models.LandingPaketSubtitleEN],
		PanduanTitleEN:       values[models.LandingPanduanTitleEN],
		PanduanSubtitleEN:    values[models.LandingPanduanSubtitleEN],
		FAQTitleEN:           values[models.LandingFAQTitleEN],
		FAQSubtitleEN:        values[models.LandingFAQSubtitleEN],
		FAQItemsEN:           DecodeFAQItems(values[models.LandingFAQItemsEN]),

		FooterDescriptionEN: values[models.LandingFooterDescriptionEN],
		FooterCopyrightEN:   values[models.LandingFooterCopyrightEN],
		FooterLinksEN:       DecodeFooterLinks(values[models.LandingFooterLinksEN]),
		FooterAddressEN:     values[models.LandingFooterAddressEN],
		FooterHoursEN:       values[models.LandingFooterHoursEN],

		UpdatedAt: updatedAt,
	}
}

// EncodeStringList menyimpan daftar teks (mis. area prioritas) sebagai JSON
// agar urutannya tetap terjaga di kolom kunci-nilai.
func EncodeStringList(items []string) string {
	if len(items) == 0 {
		return "[]"
	}
	encoded, err := json.Marshal(items)
	if err != nil {
		return "[]"
	}
	return string(encoded)
}

// DecodeStringList membaca daftar teks dari nilai JSON. Nilai yang tidak valid
// atau kosong menghasilkan daftar kosong agar halaman tidak gagal dirender.
func DecodeStringList(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return []string{}
	}
	items := []string{}
	if err := json.Unmarshal([]byte(trimmed), &items); err != nil {
		return []string{}
	}
	return items
}

// EncodeFAQItems menyimpan daftar pertanyaan-jawaban sebagai JSON agar urutan
// dan pasangannya tetap terjaga di kolom kunci-nilai.
func EncodeFAQItems(items []LandingFAQItem) string {
	if len(items) == 0 {
		return "[]"
	}
	encoded, err := json.Marshal(items)
	if err != nil {
		return "[]"
	}
	return string(encoded)
}

// DecodeFAQItems membaca daftar pertanyaan-jawaban dari nilai JSON. Nilai yang
// tidak valid atau kosong menghasilkan daftar kosong agar bagian FAQ memakai
// teks bawaan komponen alih-alih gagal dirender.
func DecodeFAQItems(raw string) []LandingFAQItem {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return []LandingFAQItem{}
	}
	items := []LandingFAQItem{}
	if err := json.Unmarshal([]byte(trimmed), &items); err != nil {
		return []LandingFAQItem{}
	}
	return items
}

// EncodeFooterLinks menyimpan daftar tautan footer sebagai JSON agar urutan
// dan pasangan label-href tetap terjaga di kolom kunci-nilai.
func EncodeFooterLinks(items []LandingFooterLink) string {
	if len(items) == 0 {
		return "[]"
	}
	encoded, err := json.Marshal(items)
	if err != nil {
		return "[]"
	}
	return string(encoded)
}

// DecodeFooterLinks membaca daftar tautan footer dari nilai JSON. Nilai yang
// tidak valid atau kosong menghasilkan daftar kosong agar footer memakai
// tautan bawaan komponen alih-alih gagal dirender.
func DecodeFooterLinks(raw string) []LandingFooterLink {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return []LandingFooterLink{}
	}
	items := []LandingFooterLink{}
	if err := json.Unmarshal([]byte(trimmed), &items); err != nil {
		return []LandingFooterLink{}
	}
	return items
}
