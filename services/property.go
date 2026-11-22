package services

import (
	"strings"

	"github.com/microcosm-cc/bluemonday"

	"enmproperty/backend/database"
	"enmproperty/backend/dto"
	"enmproperty/backend/models"
	"enmproperty/backend/pkg/slug"
	"enmproperty/backend/platform/httpx"
)

// contentPolicy membersihkan HTML dari konten yang dikirim pengguna agar aman
// ditampilkan kembali (cegah XSS).
var contentPolicy = bluemonday.UGCPolicy()

// sanitize membuang tag HTML berbahaya dari teks deskripsi.
func sanitize(html string) string { return strings.TrimSpace(contentPolicy.Sanitize(html)) }

// boostDurationDays adalah lama masa aktif satu kali boost listing (hari).
const boostDurationDays = 7

// PropertyService mengelola listing properti mitra maupun admin (BE-09).
type PropertyService struct {
	deps          Deps
	subscriptions *SubscriptionService
}

// EnforceSlot memastikan mitra masih memiliki paket aktif dan kuota listing tersisa.
func (s *PropertyService) EnforceSlot(partnerID string) error {
	subscription := s.subscriptions.Active(partnerID)
	if subscription == nil || !subscription.IsActiveAt(timeNow()) {
		return httpx.Unprocessable("Mitra belum memiliki paket aktif, silakan pilih paket terlebih dahulu")
	}

	plan, err := s.deps.Repos.Plans.GetByID(subscription.PlanID)
	if err != nil {
		return nil
	}
	if plan.IsUnlimited() {
		return nil
	}
	if s.deps.Repos.Properties.CountByPartner(partnerID) >= plan.ListingQuota {
		return httpx.Unprocessable("Kuota listing paket sudah penuh, silakan upgrade paket Anda")
	}
	return nil
}

// Create menambahkan properti baru milik mitra.
func (s *PropertyService) Create(partner *models.Partner, req dto.CreatePropertyRequest) (dto.VendorPropertyDetail, error) {
	if partner == nil {
		return dto.VendorPropertyDetail{}, httpx.BadRequest("Profil kemitraan tidak tersedia")
	}
	if err := s.EnforceSlot(partner.ID); err != nil {
		return dto.VendorPropertyDetail{}, err
	}

	property, err := s.build(partner, req, "")
	if err != nil {
		return dto.VendorPropertyDetail{}, err
	}
	if err := s.deps.Repos.Properties.Create(property); err != nil {
		return dto.VendorPropertyDetail{}, httpx.Internal(err)
	}
	return s.vendorDetail(property), nil
}

// Update mengubah data properti milik mitra.
func (s *PropertyService) Update(partner *models.Partner, id string, req dto.CreatePropertyRequest) (dto.VendorPropertyDetail, error) {
	property, err := s.owned(partner, id)
	if err != nil {
		return dto.VendorPropertyDetail{}, err
	}

	rebuilt, err := s.build(partner, req, property.ID)
	if err != nil {
		return dto.VendorPropertyDetail{}, err
	}
	applyPropertyFields(property, rebuilt)

	if req.Status != "" {
		property.Status = models.PropertyStatus(req.Status)
		if property.Status == models.PropertyStatusActive && property.PublishedAt == nil {
			now := timeNow()
			property.PublishedAt = &now
		}
	}
	if property.UnitsAvailable > property.UnitsTotal {
		property.UnitsAvailable = property.UnitsTotal
	}
	property.UpdatedAt = timeNow()

	if err := s.deps.Repos.Properties.Update(property); err != nil {
		return dto.VendorPropertyDetail{}, httpx.Internal(err)
	}
	return s.vendorDetail(property), nil
}

// Delete melakukan penghapusan lunak properti milik mitra.
func (s *PropertyService) Delete(partner *models.Partner, id string) error {
	if _, err := s.owned(partner, id); err != nil {
		return err
	}
	if err := s.deps.Repos.Properties.Delete(id); err != nil {
		if database.IsNotFound(err) {
			return httpx.NotFound("Properti tidak ditemukan")
		}
		return httpx.Internal(err)
	}
	return nil
}

// ListByPartner mengembalikan daftar properti milik mitra.
func (s *PropertyService) ListByPartner(partner *models.Partner, q dto.PropertyFilterQuery) (dto.ListResult[dto.PropertySummary], error) {
	if partner == nil {
		return dto.ListResult[dto.PropertySummary]{}, httpx.BadRequest("Profil kemitraan tidak tersedia")
	}
	query := q.ToListQuery()
	if query.Filters == nil {
		query.Filters = newFilters()
	}
	query.Filters["partner_id"] = partner.ID

	properties, total, err := s.deps.Repos.Properties.List(query)
	if err != nil {
		return dto.ListResult[dto.PropertySummary]{}, httpx.Internal(err)
	}
	summaries := dto.NewPropertySummaries(properties)
	s.attachLeadCounts(partner.ID, summaries)
	return dto.NewListResult(summaries, total), nil
}

// ListForAdmin mengembalikan daftar properti seluruh mitra untuk halaman admin.
func (s *PropertyService) ListForAdmin(q dto.PropertyFilterQuery) (dto.ListResult[dto.PropertySummary], error) {
	properties, total, err := s.deps.Repos.Properties.List(q.ToListQuery())
	if err != nil {
		return dto.ListResult[dto.PropertySummary]{}, httpx.Internal(err)
	}
	return dto.NewListResult(dto.NewPropertySummaries(properties), total), nil
}

// Get mengembalikan detail properti milik mitra beserta data privat
// Developer & PIC. Kepemilikan diperiksa ketat agar mitra tidak dapat melihat
// data PIC milik mitra lain.
func (s *PropertyService) Get(partner *models.Partner, id string) (dto.VendorPropertyDetail, error) {
	property, err := s.owned(partner, id)
	if err != nil {
		return dto.VendorPropertyDetail{}, err
	}
	return s.vendorDetail(property), nil
}

// ListDeveloperSuggestions mengembalikan daftar unik Developer & PIC yang
// pernah diisi mitra pada listing lain, dipakai untuk pengisian cepat (quick
// fill) pada formulir properti.
func (s *PropertyService) ListDeveloperSuggestions(partner *models.Partner) ([]dto.DeveloperSuggestionView, error) {
	if partner == nil {
		return nil, httpx.BadRequest("Profil kemitraan tidak tersedia")
	}

	properties, err := s.deps.Repos.Properties.ListAllByPartner(partner.ID)
	if err != nil {
		return nil, httpx.Internal(err)
	}

	seen := make(map[string]bool)
	suggestions := make([]dto.DeveloperSuggestionView, 0)
	for _, property := range properties {
		if property.IsDeleted() {
			continue
		}
		name := strings.TrimSpace(property.DeveloperName)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		suggestions = append(suggestions, dto.DeveloperSuggestionView{
			DeveloperName: name,
			PICName:       property.PICName,
			PICPhone:      property.PICPhone,
			PICAddress:    property.PICAddress,
		})
	}
	return suggestions, nil
}

// GetEntity mengambil entitas properti berdasarkan ID.
func (s *PropertyService) GetEntity(id string) (*models.Property, error) {
	property, err := s.deps.Repos.Properties.GetByID(id)
	if err != nil {
		if database.IsNotFound(err) {
			return nil, httpx.NotFound("Properti tidak ditemukan")
		}
		return nil, httpx.Internal(err)
	}
	return property, nil
}

// SetStatus mengubah status tayang properti milik mitra.
func (s *PropertyService) SetStatus(partner *models.Partner, id string, status models.PropertyStatus) (dto.VendorPropertyDetail, error) {
	property, err := s.owned(partner, id)
	if err != nil {
		return dto.VendorPropertyDetail{}, err
	}
	updated, err := s.applyStatus(property, status)
	if err != nil {
		return dto.VendorPropertyDetail{}, err
	}
	return s.vendorDetail(updated), nil
}

// SetStatusByAdmin mengubah status properti oleh pengelola platform.
func (s *PropertyService) SetStatusByAdmin(id string, status models.PropertyStatus, reason string) (dto.PropertyDetail, error) {
	_ = reason
	property, err := s.GetEntity(id)
	if err != nil {
		return dto.PropertyDetail{}, err
	}
	updated, err := s.applyStatus(property, status)
	if err != nil {
		return dto.PropertyDetail{}, err
	}
	return s.detail(updated), nil
}

// SetAvailability memperbarui jumlah unit yang masih tersedia.
func (s *PropertyService) SetAvailability(partner *models.Partner, id string, units int) (dto.VendorPropertyDetail, error) {
	property, err := s.owned(partner, id)
	if err != nil {
		return dto.VendorPropertyDetail{}, err
	}
	if units > property.UnitsTotal {
		return dto.VendorPropertyDetail{}, httpx.BadRequest("Jumlah unit tersedia tidak boleh melebihi total unit")
	}
	property.UnitsAvailable = units
	property.UpdatedAt = timeNow()
	if err := s.deps.Repos.Properties.Update(property); err != nil {
		return dto.VendorPropertyDetail{}, httpx.Internal(err)
	}
	return s.vendorDetail(property), nil
}

// SetBoost mengaktifkan atau mematikan boost sebuah listing mitra. Saat
// diaktifkan, kuota boost paket aktif ditegakkan dan masa boost ditetapkan
// selama boostDurationDays.
func (s *PropertyService) SetBoost(partner *models.Partner, id string, active bool) (dto.VendorPropertyDetail, error) {
	property, err := s.owned(partner, id)
	if err != nil {
		return dto.VendorPropertyDetail{}, err
	}

	if active {
		plan, err := s.activePlan(partner.ID)
		if err != nil {
			return dto.VendorPropertyDetail{}, err
		}
		if plan == nil || !plan.BoostEnabled || plan.BoostQuota <= 0 {
			return dto.VendorPropertyDetail{}, httpx.Unprocessable("Paket Anda belum menyediakan fitur boost listing")
		}
		if !property.BoostActive && s.activeBoostCount(partner.ID) >= plan.BoostQuota {
			return dto.VendorPropertyDetail{}, httpx.Unprocessable("Kuota boost paket sudah penuh, nonaktifkan boost lain atau upgrade paket Anda")
		}
		until := timeNow().AddDate(0, 0, boostDurationDays)
		property.BoostActive = true
		property.BoostUntil = &until
	} else {
		property.BoostActive = false
		property.BoostUntil = nil
	}
	property.UpdatedAt = timeNow()

	if err := s.deps.Repos.Properties.Update(property); err != nil {
		return dto.VendorPropertyDetail{}, httpx.Internal(err)
	}
	return s.vendorDetail(property), nil
}

// ListLeads mengembalikan catatan lead pada satu properti milik mitra, dapat
// disaring per kanal ("whatsapp" atau "form").
func (s *PropertyService) ListLeads(partner *models.Partner, propertyID, channel string) ([]dto.LeadView, error) {
	property, err := s.owned(partner, propertyID)
	if err != nil {
		return nil, err
	}

	contacts, err := s.deps.Repos.Analytics.ListContactsByProperty(property.ID)
	if err != nil {
		return nil, httpx.Internal(err)
	}

	views := make([]dto.LeadView, 0, len(contacts))
	for _, contact := range contacts {
		if channel != "" && contact.Channel != channel {
			continue
		}
		view := dto.LeadView{
			ID:        contact.ID,
			Channel:   contact.Channel,
			UserID:    contact.UserID,
			Name:      contact.Name,
			Phone:     contact.Phone,
			Message:   contact.Message,
			CreatedAt: contact.CreatedAt,
		}
		if contact.UserID != "" {
			if user, err := s.deps.Repos.Users.GetByID(contact.UserID); err == nil && user != nil {
				view.UserName = user.DisplayName()
				view.UserEmail = user.Email
			}
		}
		views = append(views, view)
	}
	return views, nil
}

// attachLeadCounts melengkapi ringkasan properti dengan jumlah lead per kanal
// (klik WhatsApp dan isi form) milik mitra.
func (s *PropertyService) attachLeadCounts(partnerID string, summaries []dto.PropertySummary) {
	if len(summaries) == 0 {
		return
	}
	contacts, err := s.deps.Repos.Analytics.ContactsByPartner(partnerID)
	if err != nil {
		return
	}
	wa := map[string]int{}
	form := map[string]int{}
	for _, contact := range contacts {
		switch contact.Channel {
		case "whatsapp":
			wa[contact.PropertyID]++
		case "form":
			form[contact.PropertyID]++
		}
	}
	for i := range summaries {
		summaries[i].WaContactCount = wa[summaries[i].ID]
		summaries[i].FormContactCount = form[summaries[i].ID]
	}
}

// activePlan mengembalikan paket dari langganan aktif mitra, atau nil bila
// mitra tidak memiliki langganan aktif.
func (s *PropertyService) activePlan(partnerID string) (*models.Plan, error) {
	subscription := s.subscriptions.Active(partnerID)
	if subscription == nil || !subscription.IsActiveAt(timeNow()) {
		return nil, nil
	}
	plan, err := s.deps.Repos.Plans.GetByID(subscription.PlanID)
	if err != nil {
		return nil, nil
	}
	return plan, nil
}

// activeBoostCount menghitung listing mitra yang sedang di-boost dan belum
// kedaluwarsa.
func (s *PropertyService) activeBoostCount(partnerID string) int {
	filters := newFilters()
	filters["partner_id"] = partnerID
	filters["boost_active"] = "true"

	properties, _, err := s.deps.Repos.Properties.List(database.ListQuery{Filters: filters})
	if err != nil {
		return 0
	}
	now := timeNow()
	count := 0
	for _, property := range properties {
		if property.BoostUntil == nil || property.BoostUntil.After(now) {
			count++
		}
	}
	return count
}

// AdminCreateForFree menambahkan properti atas nama mitra paket Free.
func (s *PropertyService) AdminCreateForFree(req dto.AdminCreatePropertyRequest) (dto.PropertyDetail, error) {
	partner, err := s.deps.Repos.Partners.GetByID(req.PartnerID)
	if err != nil {
		if database.IsNotFound(err) {
			return dto.PropertyDetail{}, httpx.NotFound("Mitra tidak ditemukan")
		}
		return dto.PropertyDetail{}, httpx.Internal(err)
	}

	property, err := s.build(partner, req.CreatePropertyRequest, "")
	if err != nil {
		return dto.PropertyDetail{}, err
	}
	if req.Publish {
		now := timeNow()
		property.Status = models.PropertyStatusActive
		if property.PublishedAt == nil {
			property.PublishedAt = &now
		}
	} else if req.Status == "" {
		// Tanpa permintaan publikasi eksplisit, listing buatan admin tetap draf
		// (perilaku lama) meski `build` kini menayangkan listing mitra secara bawaan.
		property.Status = models.PropertyStatusDraft
		property.PublishedAt = nil
	}
	if err := s.deps.Repos.Properties.Create(property); err != nil {
		return dto.PropertyDetail{}, httpx.Internal(err)
	}
	return s.detail(property), nil
}

// AdminUpdate mengubah data properti mitra oleh pengelola platform.
func (s *PropertyService) AdminUpdate(id string, req dto.AdminUpdatePropertyRequest) (dto.PropertyDetail, error) {
	property, err := s.GetEntity(id)
	if err != nil {
		return dto.PropertyDetail{}, err
	}

	if req.Title != nil {
		property.Title = strings.TrimSpace(*req.Title)
		property.Slug = s.uniqueSlug(property.Title, property.ID)
	}
	if req.Description != nil {
		property.Description = sanitize(*req.Description)
	}
	if req.ListingType != nil {
		property.ListingType = models.ListingType(*req.ListingType)
	}
	if req.PropertyType != nil {
		property.PropertyType = models.PropertyType(*req.PropertyType)
	}
	if req.Address != nil {
		property.Address = strings.TrimSpace(*req.Address)
	}
	if req.City != nil {
		property.City = strings.TrimSpace(*req.City)
	}
	if req.Province != nil {
		property.Province = strings.TrimSpace(*req.Province)
	}
	if req.District != nil {
		property.District = strings.TrimSpace(*req.District)
	}
	if req.Latitude != nil {
		property.Latitude = *req.Latitude
	}
	if req.Longitude != nil {
		property.Longitude = *req.Longitude
	}
	if req.Price != nil {
		property.Price = *req.Price
	}
	if req.PricePeriod != nil {
		property.PricePeriod = models.PricePeriod(*req.PricePeriod)
	}
	if req.LandArea != nil {
		property.LandArea = *req.LandArea
	}
	if req.BuildingArea != nil {
		property.BuildingArea = *req.BuildingArea
	}
	if req.Bedrooms != nil {
		property.Bedrooms = *req.Bedrooms
	}
	if req.Bathrooms != nil {
		property.Bathrooms = *req.Bathrooms
	}
	if req.Facilities != nil {
		property.Facilities = cleanList(req.Facilities)
	}
	if req.UnitsTotal != nil {
		property.UnitsTotal = *req.UnitsTotal
		if property.UnitsAvailable > property.UnitsTotal {
			property.UnitsAvailable = property.UnitsTotal
		}
	}
	if req.UnitsAvailable != nil {
		property.UnitsAvailable = *req.UnitsAvailable
	}
	if req.Status != nil {
		property.Status = models.PropertyStatus(*req.Status)
		if property.Status == models.PropertyStatusActive && property.PublishedAt == nil {
			now := timeNow()
			property.PublishedAt = &now
		}
	}
	if req.DeveloperName != nil {
		property.DeveloperName = strings.TrimSpace(*req.DeveloperName)
	}
	if req.PICName != nil {
		property.PICName = strings.TrimSpace(*req.PICName)
	}
	if req.PICPhone != nil {
		property.PICPhone = strings.TrimSpace(*req.PICPhone)
	}
	if req.PICAddress != nil {
		property.PICAddress = strings.TrimSpace(*req.PICAddress)
	}
	property.UpdatedAt = timeNow()

	if err := s.deps.Repos.Properties.Update(property); err != nil {
		return dto.PropertyDetail{}, httpx.Internal(err)
	}
	return s.detail(property), nil
}

// applyStatus menyimpan perubahan status properti dan mengembalikan entitas
// terbaru agar pemanggil dapat membentuk detail sesuai konteks (publik/mitra).
func (s *PropertyService) applyStatus(property *models.Property, status models.PropertyStatus) (*models.Property, error) {
	now := timeNow()
	property.Status = status
	if status == models.PropertyStatusActive && property.PublishedAt == nil {
		property.PublishedAt = &now
	}
	property.UpdatedAt = now

	if err := s.deps.Repos.Properties.Update(property); err != nil {
		return nil, httpx.Internal(err)
	}
	return property, nil
}

// build menyusun entitas properti dari permintaan pembuatan mitra.
func (s *PropertyService) build(partner *models.Partner, req dto.CreatePropertyRequest, excludeID string) (*models.Property, error) {
	listingType := models.ListingType(req.ListingType)
	if !listingType.Valid() {
		return nil, httpx.BadRequest("Jenis penawaran tidak dikenal")
	}
	propertyType := models.PropertyType(req.PropertyType)
	if !propertyType.Valid() {
		return nil, httpx.BadRequest("Jenis properti tidak dikenal")
	}
	period := models.PricePeriod(req.PricePeriod)
	if period != "" && !period.Valid() {
		return nil, httpx.BadRequest("Periode harga tidak dikenal")
	}
	if listingType != models.ListingTypeRent {
		period = ""
	}

	now := timeNow()
	// Listing baru langsung tayang agar tampil di katalog publik tanpa perlu
	// diubah manual; status draf hanya dipakai bila mitra memilihnya eksplisit.
	status := models.PropertyStatusActive
	if req.Status == string(models.PropertyStatusDraft) {
		status = models.PropertyStatusDraft
	}

	property := &models.Property{
		ID:             newID(),
		PartnerID:      partner.ID,
		PartnerName:    partner.BusinessName,
		Slug:           s.uniqueSlug(req.Title, excludeID),
		Title:          strings.TrimSpace(req.Title),
		Description:    sanitize(req.Description),
		ListingType:    listingType,
		PropertyType:   propertyType,
		Address:        strings.TrimSpace(req.Address),
		City:           strings.TrimSpace(req.City),
		Province:       strings.TrimSpace(req.Province),
		District:       strings.TrimSpace(req.District),
		Latitude:       req.Latitude,
		Longitude:      req.Longitude,
		Price:          req.Price,
		PricePeriod:    period,
		LandArea:       req.LandArea,
		BuildingArea:   req.BuildingArea,
		Bedrooms:       req.Bedrooms,
		Bathrooms:      req.Bathrooms,
		Facilities:     cleanList(req.Facilities),
		UnitsTotal:     req.UnitsTotal,
		UnitsAvailable: req.UnitsTotal,
		Status:         status,
		// Data Developer & PIC (privat): hanya tampil pada sisi mitra/admin.
		DeveloperName: strings.TrimSpace(req.DeveloperName),
		PICName:       strings.TrimSpace(req.PICName),
		PICPhone:      strings.TrimSpace(req.PICPhone),
		PICAddress:    strings.TrimSpace(req.PICAddress),
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if status == models.PropertyStatusActive {
		property.PublishedAt = &now
	}
	return property, nil
}

// owned mengambil properti dan memastikan kepemilikannya oleh mitra.
func (s *PropertyService) owned(partner *models.Partner, id string) (*models.Property, error) {
	if partner == nil {
		return nil, httpx.BadRequest("Profil kemitraan tidak tersedia")
	}
	property, err := s.GetEntity(id)
	if err != nil {
		return nil, err
	}
	if property.PartnerID != partner.ID {
		return nil, httpx.Forbidden("Anda tidak berhak mengubah properti ini")
	}
	return property, nil
}

// uniqueSlug memastikan slug properti unik dengan menambahkan akhiran numerik.
func (s *PropertyService) uniqueSlug(title, excludeID string) string {
	base := slug.Make(title)
	if base == "" {
		base = "properti"
	}
	candidate := base
	for seq := 2; s.deps.Repos.Properties.SlugExists(candidate, excludeID); seq++ {
		candidate = slug.MakeWithSuffix(title, seq)
	}
	return candidate
}

// detail membentuk detail properti beserta ringkasan mitranya.
func (s *PropertyService) detail(property *models.Property) dto.PropertyDetail {
	view := dto.NewPropertyDetail(property)
	if partner, err := s.deps.Repos.Partners.GetByID(property.PartnerID); err == nil && partner != nil {
		view.Partner = &dto.PartnerSummary{
			ID:           partner.ID,
			BusinessName: partner.BusinessName,
			PICName:      partner.PICName,
			Phone:        partner.Phone,
			Email:        partner.Email,
			City:         partner.City,
			Province:     partner.Province,
		}
		view.PartnerName = partner.BusinessName
	}
	return view
}

// vendorDetail membentuk detail properti milik mitra yang turut menyertakan
// data PRIVAT Developer & PIC.
//
// PENTING: hanya dipakai oleh service yang melayani endpoint mitra terautentikasi
// (create/update/detail/status/availability/boost). Endpoint publik tetap memakai
// `detail` agar data Developer & PIC tidak pernah terkirim ke pengunjung.
func (s *PropertyService) vendorDetail(property *models.Property) dto.VendorPropertyDetail {
	view := dto.NewVendorPropertyDetail(property)
	if partner, err := s.deps.Repos.Partners.GetByID(property.PartnerID); err == nil && partner != nil {
		view.Partner = &dto.PartnerSummary{
			ID:           partner.ID,
			BusinessName: partner.BusinessName,
			PICName:      partner.PICName,
			Phone:        partner.Phone,
			Email:        partner.Email,
			City:         partner.City,
			Province:     partner.Province,
		}
		view.PartnerName = partner.BusinessName
	}
	return view
}

// applyPropertyFields menyalin bidang yang dapat diubah dari satu entitas ke entitas lain.
func applyPropertyFields(dst, src *models.Property) {
	dst.Slug = src.Slug
	dst.Title = src.Title
	dst.Description = src.Description
	dst.ListingType = src.ListingType
	dst.PropertyType = src.PropertyType
	dst.Address = src.Address
	dst.City = src.City
	dst.Province = src.Province
	dst.District = src.District
	dst.Latitude = src.Latitude
	dst.Longitude = src.Longitude
	dst.Price = src.Price
	dst.PricePeriod = src.PricePeriod
	dst.LandArea = src.LandArea
	dst.BuildingArea = src.BuildingArea
	dst.Bedrooms = src.Bedrooms
	dst.Bathrooms = src.Bathrooms
	dst.Facilities = src.Facilities
	dst.UnitsTotal = src.UnitsTotal
	dst.UnitsAvailable = src.UnitsAvailable
	dst.PartnerName = src.PartnerName
	dst.DeveloperName = src.DeveloperName
	dst.PICName = src.PICName
	dst.PICPhone = src.PICPhone
	dst.PICAddress = src.PICAddress
}
