package campaigns

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/ads"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/middleware"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/response"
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
	items, err := h.service.List(r.Context(), wsID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load campaigns")
		return
	}
	response.JSON(w, http.StatusOK, items)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}

	var req CreateCampaignInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32*1024)).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Malformed JSON request body")
		return
	}

	dto, err := h.service.Create(r.Context(), wsID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidChannel),
			errors.Is(err, ErrInvalidObjective),
			errors.Is(err, ErrCampaignNameReq),
			errors.Is(err, ErrInvalidBudget),
			errors.Is(err, ErrInvalidCreative),
			errors.Is(err, ErrInvalidAccount):
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		case errors.Is(err, ErrAdsUnavailable), errors.Is(err, ads.ErrAdsDisabled):
			response.Error(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create campaign")
		}
		return
	}
	response.JSON(w, http.StatusCreated, dto)
}

func (h *Handler) Launch(w http.ResponseWriter, r *http.Request) {
	h.handleAction(w, r, h.service.Launch)
}

func (h *Handler) Pause(w http.ResponseWriter, r *http.Request) {
	h.handleAction(w, r, h.service.Pause)
}

func (h *Handler) Resume(w http.ResponseWriter, r *http.Request) {
	h.handleAction(w, r, h.service.Resume)
}

func (h *Handler) handleAction(
	w http.ResponseWriter,
	r *http.Request,
	fn func(ctx context.Context, wsID, campID uuid.UUID) (*CampaignDTO, error),
) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	campID, err := uuid.Parse(chi.URLParam(r, "campaignId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_CAMPAIGN_ID", "Invalid campaign ID")
		return
	}

	dto, err := fn(r.Context(), wsID, campID)
	if err != nil {
		switch {
		case errors.Is(err, ErrCampaignNotFound):
			response.Error(w, http.StatusNotFound, "CAMPAIGN_NOT_FOUND", err.Error())
		case errors.Is(err, ErrInvalidTransition):
			response.Error(w, http.StatusConflict, "INVALID_TRANSITION", err.Error())
		case errors.Is(err, ErrAdsUnavailable), errors.Is(err, ads.ErrAdsDisabled):
			response.Error(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", err.Error())
		case errors.Is(err, ads.ErrAdProviderFailed):
			response.Error(w, http.StatusBadGateway, "AD_PROVIDER_ERROR", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Campaign action failed")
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
	campID, err := uuid.Parse(chi.URLParam(r, "campaignId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_CAMPAIGN_ID", "Invalid campaign ID")
		return
	}

	if err := h.service.Delete(r.Context(), wsID, campID); err != nil {
		if errors.Is(err, ErrCampaignNotFound) {
			response.Error(w, http.StatusNotFound, "CAMPAIGN_NOT_FOUND", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete campaign")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "Campaign deleted"})
}
