package services

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"enmproperty/backend/dto"
	"enmproperty/backend/models"
	"enmproperty/backend/platform/httpx"
)

// LandingService mengelola konten landing page (CMS Landing Page) dan memicu
// revalidasi ISR pada frontend setelah perubahan dipublikasikan.
type LandingService struct {
	deps Deps

	mu     sync.RWMutex
	cached *dto.LandingContentView
}

// Content mengembalikan konten landing page siap pakai. Hasilnya di-cache
// sampai ada perubahan agar endpoint publik tidak menyentuh repository pada
// setiap permintaan.
func (s *LandingService) Content() dto.LandingContentView {
	if cached := s.loadCache(); cached != nil {
		return *cached
	}

	view := dto.NewLandingContentView(s.deps.Repos.Landings.All())
	s.storeCache(&view)
	return view
}

// Update menyimpan seluruh konten landing page lalu menyegarkan cache.
func (s *LandingService) Update(actorID string, req dto.UpdateLandingRequest) (dto.LandingContentView, error) {
	now := timeNow()
	values := map[string]string{
		models.LandingHeroTitle:       strings.TrimSpace(req.HeroTitle),
		models.LandingHeroSubtitle:    strings.TrimSpace(req.HeroSubtitle),
		models.LandingHeroCTAText:     strings.TrimSpace(req.HeroCTAText),
		models.LandingHeroImageURL:    cleanURL(req.HeroImageURL),
		models.LandingHeroImages:      dto.EncodeStringList(cleanURLs(req.HeroImages)),
		models.LandingHeroEyebrow:     strings.TrimSpace(req.HeroEyebrow),
		models.LandingHeroCTA2Text:    strings.TrimSpace(req.HeroCTA2Text),
		models.LandingHeroNote:        strings.TrimSpace(req.HeroNote),
		models.LandingMetaTitle:       strings.TrimSpace(req.MetaTitle),
		models.LandingMetaDescription: strings.TrimSpace(req.MetaDescription),
		models.LandingMetaOGImage:     cleanURL(req.MetaOGImage),
		models.LandingHighlightAreas:  dto.EncodeStringList(cleanTeks(req.HighlightAreas)),
		models.LandingCTATitle:        strings.TrimSpace(req.CTATitle),
		models.LandingCTADescription:  strings.TrimSpace(req.CTADescription),

		models.LandingKeunggulanTitle:        strings.TrimSpace(req.KeunggulanTitle),
		models.LandingKeunggulanSubtitle:     strings.TrimSpace(req.KeunggulanSubtitle),
		models.LandingPropertiTitle:          strings.TrimSpace(req.PropertiTitle),
		models.LandingPropertiSubtitle:       strings.TrimSpace(req.PropertiSubtitle),
		models.LandingPaketTitle:             strings.TrimSpace(req.PaketTitle),
		models.LandingPaketSubtitle:          strings.TrimSpace(req.PaketSubtitle),
		models.LandingPanduanTitle:           strings.TrimSpace(req.PanduanTitle),
		models.LandingPanduanSubtitle:        strings.TrimSpace(req.PanduanSubtitle),
		models.LandingFAQTitle:               strings.TrimSpace(req.FAQTitle),
		models.LandingFAQSubtitle:            strings.TrimSpace(req.FAQSubtitle),
		models.LandingFAQItems:               dto.EncodeFAQItems(cleanFAQ(req.FAQItems)),
		models.LandingKeunggulanItems:        dto.EncodeItems(cleanItems(req.KeunggulanItems)),
		models.LandingPanduanLangkah:         dto.EncodeItems(cleanItems(req.PanduanLangkah)),
		models.LandingPanduanSebelumTitle:    strings.TrimSpace(req.PanduanSebelumTitle),
		models.LandingPanduanSebelumSubtitle: strings.TrimSpace(req.PanduanSebelumSubtitle),
		models.LandingPanduanPersiapan:       dto.EncodeItems(cleanItems(req.PanduanPersiapan)),
		models.LandingPanduanAlur:            dto.EncodeItems(cleanItems(req.PanduanAlur)),

		models.LandingFooterBrandInitial: strings.TrimSpace(req.FooterBrandInitial),
		models.LandingFooterBrandName:    strings.TrimSpace(req.FooterBrandName),
		models.LandingFooterDescription:  strings.TrimSpace(req.FooterDescription),
		models.LandingFooterCopyright:    strings.TrimSpace(req.FooterCopyright),
		models.LandingFooterLinks:        dto.EncodeFooterLinks(cleanFooterLinks(req.FooterLinks)),
		models.LandingFooterAddress:      strings.TrimSpace(req.FooterAddress),
		models.LandingFooterPhone:        strings.TrimSpace(req.FooterPhone),
		models.LandingFooterEmail:        strings.TrimSpace(req.FooterEmail),
		models.LandingFooterHours:        strings.TrimSpace(req.FooterHours),
		models.LandingFooterInstagram:    strings.TrimSpace(req.FooterInstagram),
		models.LandingFooterTiktok:       strings.TrimSpace(req.FooterTiktok),
		models.LandingFooterLinkedin:     strings.TrimSpace(req.FooterLinkedin),

		models.LandingHeroTitleEN:       strings.TrimSpace(req.HeroTitleEN),
		models.LandingHeroSubtitleEN:    strings.TrimSpace(req.HeroSubtitleEN),
		models.LandingHeroCTATextEN:     strings.TrimSpace(req.HeroCTATextEN),
		models.LandingHeroEyebrowEN:     strings.TrimSpace(req.HeroEyebrowEN),
		models.LandingHeroCTA2TextEN:    strings.TrimSpace(req.HeroCTA2TextEN),
		models.LandingHeroNoteEN:        strings.TrimSpace(req.HeroNoteEN),
		models.LandingMetaTitleEN:       strings.TrimSpace(req.MetaTitleEN),
		models.LandingMetaDescriptionEN: strings.TrimSpace(req.MetaDescriptionEN),
		models.LandingCTATitleEN:        strings.TrimSpace(req.CTATitleEN),
		models.LandingCTADescriptionEN:  strings.TrimSpace(req.CTADescriptionEN),

		models.LandingKeunggulanTitleEN:        strings.TrimSpace(req.KeunggulanTitleEN),
		models.LandingKeunggulanSubtitleEN:     strings.TrimSpace(req.KeunggulanSubtitleEN),
		models.LandingPropertiTitleEN:          strings.TrimSpace(req.PropertiTitleEN),
		models.LandingPropertiSubtitleEN:       strings.TrimSpace(req.PropertiSubtitleEN),
		models.LandingPaketTitleEN:             strings.TrimSpace(req.PaketTitleEN),
		models.LandingPaketSubtitleEN:          strings.TrimSpace(req.PaketSubtitleEN),
		models.LandingPanduanTitleEN:           strings.TrimSpace(req.PanduanTitleEN),
		models.LandingPanduanSubtitleEN:        strings.TrimSpace(req.PanduanSubtitleEN),
		models.LandingFAQTitleEN:               strings.TrimSpace(req.FAQTitleEN),
		models.LandingFAQSubtitleEN:            strings.TrimSpace(req.FAQSubtitleEN),
		models.LandingFAQItemsEN:               dto.EncodeFAQItems(cleanFAQ(req.FAQItemsEN)),
		models.LandingKeunggulanItemsEN:        dto.EncodeItems(cleanItems(req.KeunggulanItemsEN)),
		models.LandingPanduanLangkahEN:         dto.EncodeItems(cleanItems(req.PanduanLangkahEN)),
		models.LandingPanduanSebelumTitleEN:    strings.TrimSpace(req.PanduanSebelumTitleEN),
		models.LandingPanduanSebelumSubtitleEN: strings.TrimSpace(req.PanduanSebelumSubtitleEN),
		models.LandingPanduanPersiapanEN:       dto.EncodeItems(cleanItems(req.PanduanPersiapanEN)),
		models.LandingPanduanAlurEN:            dto.EncodeItems(cleanItems(req.PanduanAlurEN)),

		models.LandingFooterDescriptionEN: strings.TrimSpace(req.FooterDescriptionEN),
		models.LandingFooterCopyrightEN:   strings.TrimSpace(req.FooterCopyrightEN),
		models.LandingFooterLinksEN:       dto.EncodeFooterLinks(cleanFooterLinks(req.FooterLinksEN)),
		models.LandingFooterAddressEN:     strings.TrimSpace(req.FooterAddressEN),
		models.LandingFooterHoursEN:       strings.TrimSpace(req.FooterHoursEN),
	}

	for key, value := range values {
		item := &models.LandingContent{
			Key:       key,
			Value:     value,
			UpdatedBy: actorID,
			UpdatedAt: now,
		}
		if err := s.deps.Repos.Landings.Set(item); err != nil {
			return dto.LandingContentView{}, httpx.Internal(err)
		}
	}

	return s.refresh(), nil
}

// Revalidate memicu revalidasi ISR halaman landing page pada frontend melalui
// webhook /api/revalidate. Dipanggil tombol "Publish Perubahan Landing Page".
func (s *LandingService) Revalidate(ctx context.Context) error {
	return revalidateFrontend(ctx, s.deps, "/")
}

// revalidateFrontend memanggil webhook /api/revalidate pada frontend untuk
// membuang cache satu path halaman. Dipakai halaman landing (path "/") maupun
// halaman legal ("/agreement", "/disclaimer", "/privacy-policy").
func revalidateFrontend(ctx context.Context, deps Deps, path string) error {
	token := strings.TrimSpace(deps.Config.App.RevalidationToken)
	base := strings.TrimRight(strings.TrimSpace(deps.Config.App.FrontendURL), "/")
	if token == "" || base == "" {
		return httpx.Unprocessable("Revalidasi belum dikonfigurasi pada server")
	}

	endpoint := base + "/api/revalidate?secret=" + url.QueryEscape(token) + "&path=" + url.QueryEscape(path)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return httpx.Internal(err)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return httpx.Internal(err)
	}
	defer response.Body.Close()

	if response.StatusCode >= http.StatusMultipleChoices {
		return httpx.Unprocessable("Revalidasi halaman gagal (status " + response.Status + ")")
	}
	return nil
}

// refresh membaca ulang konten dari repository dan memperbarui cache.
func (s *LandingService) refresh() dto.LandingContentView {
	view := dto.NewLandingContentView(s.deps.Repos.Landings.All())
	s.storeCache(&view)
	return view
}

// cleanURL membuang pembungkus yang kerap ikut tersalin saat menempel URL
// (backtick atau kutip) beserta spasi di ujungnya. Tanpa pembersihan ini,
// `https://situs/gambar.jpg` tersimpan apa adanya dan gagal dimuat di halaman.
func cleanURL(nilai string) string {
	bersih := strings.Trim(strings.TrimSpace(nilai), "`")
	bersih = strings.TrimSpace(bersih)
	if len(bersih) >= 2 {
		kutipPertama := bersih[0]
		kutipTerakhir := bersih[len(bersih)-1]
		if (kutipPertama == '"' && kutipTerakhir == '"') || (kutipPertama == '\'' && kutipTerakhir == '\'') {
			bersih = strings.TrimSpace(bersih[1 : len(bersih)-1])
		}
	}
	return bersih
}

// cleanURLs membersihkan setiap URL lalu membuang yang kosong dan duplikat
// tanpa mengubah urutan.
func cleanURLs(items []string) []string {
	hasil := make([]string, 0, len(items))
	terlihat := make(map[string]struct{}, len(items))
	for _, item := range items {
		bersih := cleanURL(item)
		if bersih == "" {
			continue
		}
		if _, ada := terlihat[bersih]; ada {
			continue
		}
		terlihat[bersih] = struct{}{}
		hasil = append(hasil, bersih)
	}
	return hasil
}

// cleanTeks membuang teks kosong dan duplikat tanpa mengubah urutan.
func cleanTeks(items []string) []string {
	hasil := make([]string, 0, len(items))
	terlihat := make(map[string]struct{}, len(items))
	for _, item := range items {
		bersih := strings.TrimSpace(item)
		if bersih == "" {
			continue
		}
		if _, ada := terlihat[bersih]; ada {
			continue
		}
		terlihat[bersih] = struct{}{}
		hasil = append(hasil, bersih)
	}
	return hasil
}

// cleanFAQ membuang pasangan pertanyaan-jawaban yang tidak lengkap (salah satu
// sisi kosong) tanpa mengubah urutan.
func cleanFAQ(items []dto.LandingFAQItem) []dto.LandingFAQItem {
	hasil := make([]dto.LandingFAQItem, 0, len(items))
	for _, item := range items {
		tanya := strings.TrimSpace(item.Tanya)
		jawab := strings.TrimSpace(item.Jawab)
		if tanya == "" || jawab == "" {
			continue
		}
		hasil = append(hasil, dto.LandingFAQItem{Tanya: tanya, Jawab: jawab})
	}
	return hasil
}

// cleanItems membuang kartu/butir berjudul yang seluruhnya kosong tanpa
// mengubah urutan. Butir dengan judul kosong namun deskripsi terisi tetap
// dipertahankan agar suntingan bertahap admin tidak hilang.
func cleanItems(items []dto.LandingItem) []dto.LandingItem {
	hasil := make([]dto.LandingItem, 0, len(items))
	for _, item := range items {
		judul := strings.TrimSpace(item.Judul)
		deskripsi := strings.TrimSpace(item.Deskripsi)
		if judul == "" && deskripsi == "" {
			continue
		}
		hasil = append(hasil, dto.LandingItem{Judul: judul, Deskripsi: deskripsi})
	}
	return hasil
}

// cleanFooterLinks membuang tautan footer yang tidak lengkap (label atau href
// kosong) tanpa mengubah urutan.
func cleanFooterLinks(items []dto.LandingFooterLink) []dto.LandingFooterLink {
	hasil := make([]dto.LandingFooterLink, 0, len(items))
	for _, item := range items {
		label := strings.TrimSpace(item.Label)
		href := cleanURL(item.Href)
		if label == "" || href == "" {
			continue
		}
		hasil = append(hasil, dto.LandingFooterLink{Label: label, Href: href})
	}
	return hasil
}

// loadCache membaca konten landing dari cache.
func (s *LandingService) loadCache() *dto.LandingContentView {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cached
}

// storeCache menyimpan konten landing ke cache.
func (s *LandingService) storeCache(view *dto.LandingContentView) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cached = view
}
