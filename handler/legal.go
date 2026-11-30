package handler

import (
	"github.com/gin-gonic/gin"

	"enmproperty/backend/dto"
	"enmproperty/backend/middleware"
	"enmproperty/backend/models"
	"enmproperty/backend/platform/httpx"
	"enmproperty/backend/services"
)

// LegalHandler menyajikan halaman legal publik (read-only) dan mengelolanya
// lewat CMS "Halaman Legal" pada dashboard admin.
type LegalHandler struct {
	services *services.Services
}

// NewLegalHandler membuat handler halaman legal.
func NewLegalHandler(svc *services.Services) *LegalHandler {
	return &LegalHandler{services: svc}
}

// List mengembalikan seluruh halaman legal untuk editor CMS.
func (h *LegalHandler) List(c *gin.Context) {
	httpx.OK(c, h.services.Legal.List())
}

// Get mengembalikan satu halaman legal publik berdasarkan slug.
func (h *LegalHandler) Get(c *gin.Context) {
	var params dto.LegalPageParam
	if !middleware.BindURI(c, &params) {
		return
	}

	view, err := h.services.Legal.Get(params.Slug)
	if err != nil {
		httpx.Respond(c, err)
		return
	}
	httpx.OK(c, view)
}

// Update menyimpan perubahan judul/isi satu halaman legal dari CMS.
func (h *LegalHandler) Update(c *gin.Context) {
	var params dto.LegalPageParam
	if !middleware.BindURI(c, &params) {
		return
	}

	var req dto.UpdateLegalPageRequest
	if !middleware.BindJSON(c, &req) {
		return
	}

	actor := middleware.CurrentUser(c)
	actorID := ""
	if actor != nil {
		actorID = actor.ID
	}

	view, err := h.services.Legal.Update(c.Request.Context(), actorID, params.Slug, req)
	if err != nil {
		httpx.Respond(c, err)
		return
	}

	middleware.SetAudit(c, middleware.AuditEntry{
		Action: models.AuditActionUpdate,
		Entity: "legal_page",
		Note:   "halaman legal diperbarui (" + params.Slug + ")",
	})
	httpx.OK(c, view)
}

// Reset mengembalikan isi satu halaman legal ke versi bawaan.
func (h *LegalHandler) Reset(c *gin.Context) {
	var params dto.LegalPageParam
	if !middleware.BindURI(c, &params) {
		return
	}

	actor := middleware.CurrentUser(c)
	actorID := ""
	if actor != nil {
		actorID = actor.ID
	}

	view, err := h.services.Legal.Reset(c.Request.Context(), actorID, params.Slug)
	if err != nil {
		httpx.Respond(c, err)
		return
	}

	middleware.SetAudit(c, middleware.AuditEntry{
		Action: models.AuditActionUpdate,
		Entity: "legal_page",
		Note:   "halaman legal dikembalikan ke default (" + params.Slug + ")",
	})
	httpx.OK(c, view)
}
