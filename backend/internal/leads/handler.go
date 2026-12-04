package leads

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/middleware"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/response"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/social"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	q := r.URL.Query()
	items, err := h.service.List(r.Context(), wsID, q.Get("status"), q.Get("source"), q.Get("search"))
	if err != nil {
		if errors.Is(err, ErrInvalidLeadStatus) || errors.Is(err, ErrInvalidLeadSource) {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load leads")
		return
	}
	response.JSON(w, http.StatusOK, items)
}

func (h *Handler) GetDetail(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	leadID, err := uuid.Parse(chi.URLParam(r, "leadId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_LEAD_ID", "Invalid lead ID")
		return
	}
	detail, err := h.service.GetDetail(r.Context(), wsID, leadID)
	if err != nil {
		if errors.Is(err, ErrLeadNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load lead")
		return
	}
	response.JSON(w, http.StatusOK, detail)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	var req CreateLeadInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32*1024)).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Malformed JSON request body")
		return
	}
	dto, err := h.service.CreateManual(r.Context(), wsID, req)
	if err != nil {
		if errors.Is(err, ErrInvalidLeadSource) || errors.Is(err, ErrMissingContactInfo) {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create lead")
		return
	}
	response.JSON(w, http.StatusCreated, dto)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	leadID, err := uuid.Parse(chi.URLParam(r, "leadId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_LEAD_ID", "Invalid lead ID")
		return
	}
	var req UpdateLeadInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32*1024)).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Malformed JSON request body")
		return
	}
	dto, err := h.service.Update(r.Context(), wsID, leadID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidLeadStatus):
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		case errors.Is(err, ErrLeadNotFound):
			response.Error(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update lead")
		}
		return
	}
	response.JSON(w, http.StatusOK, dto)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	leadID, err := uuid.Parse(chi.URLParam(r, "leadId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_LEAD_ID", "Invalid lead ID")
		return
	}
	if err := h.service.Delete(r.Context(), wsID, leadID); err != nil {
		if errors.Is(err, ErrLeadNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete lead")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *Handler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	q := r.URL.Query()
	csvBytes, err := h.service.ExportCSV(r.Context(), wsID, q.Get("status"), q.Get("source"), q.Get("search"))
	if err != nil {
		if errors.Is(err, ErrInvalidLeadStatus) || errors.Is(err, ErrInvalidLeadSource) {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to export leads")
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="leads.csv"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(csvBytes)
}

func (h *Handler) SendWhatsApp(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	leadID, err := uuid.Parse(chi.URLParam(r, "leadId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_LEAD_ID", "Invalid lead ID")
		return
	}
	var req SendWhatsAppInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Malformed JSON request body")
		return
	}
	act, err := h.service.SendWhatsAppMessage(r.Context(), wsID, leadID, req.Message)
	if err != nil {
		switch {
		case errors.Is(err, ErrEmptyMessage), errors.Is(err, ErrMissingPhone):
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		case errors.Is(err, ErrLeadNotFound):
			response.Error(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		case errors.Is(err, ErrWhatsAppUnavailable), errors.Is(err, social.ErrSocialDisabled):
			response.Error(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", err.Error())
		default:
			response.Error(w, http.StatusBadGateway, "WHATSAPP_SEND_FAILED", "Failed to send WhatsApp message")
		}
		return
	}
	response.JSON(w, http.StatusOK, act)
}

func (h *Handler) GetAutoReply(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	cfg, err := h.service.GetAutoReply(r.Context(), wsID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load auto-reply settings")
		return
	}
	response.JSON(w, http.StatusOK, cfg)
}

func (h *Handler) UpsertAutoReply(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	var req UpsertAutoReplyInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Malformed JSON request body")
		return
	}
	cfg, err := h.service.UpsertAutoReply(r.Context(), wsID, req)
	if err != nil {
		if errors.Is(err, ErrInvalidTriggerSource) {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update auto-reply settings")
		return
	}
	response.JSON(w, http.StatusOK, cfg)
}

func (h *Handler) VerifyMetaWebhook(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	challenge, err := h.service.VerifyMetaWebhook(q.Get("hub.mode"), q.Get("hub.verify_token"), q.Get("hub.challenge"))
	if err != nil {
		if errors.Is(err, ErrWebhookNotConfigured) {
			response.Error(w, http.StatusServiceUnavailable, "WEBHOOK_NOT_CONFIGURED", err.Error())
			return
		}
		response.Error(w, http.StatusForbidden, "INVALID_VERIFY_TOKEN", "Webhook verification failed")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(challenge))
}

func (h *Handler) HandleMetaWebhook(w http.ResponseWriter, r *http.Request) {
	rawBody, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 256*1024))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_BODY", "Failed to read webhook payload")
		return
	}
	sig := r.Header.Get("X-Hub-Signature-256")
	res, err := h.service.HandleMetaLeadWebhook(r.Context(), sig, rawBody)
	if err != nil {
		switch {
		case errors.Is(err, ErrWebhookNotConfigured):
			response.Error(w, http.StatusServiceUnavailable, "WEBHOOK_NOT_CONFIGURED", err.Error())
		case errors.Is(err, ErrInvalidWebhookSignature):
			response.Error(w, http.StatusUnauthorized, "INVALID_SIGNATURE", err.Error())
		default:
			response.Error(w, http.StatusBadRequest, "WEBHOOK_PROCESSING_FAILED", "Failed to process webhook payload")
		}
		return
	}
	response.JSON(w, http.StatusOK, res)
}
