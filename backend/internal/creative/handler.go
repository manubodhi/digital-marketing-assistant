package creative

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/ai"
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

	limit := int32(24)
	offset := int32(0)
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		if parsed, err := strconv.Atoi(rawLimit); err == nil && parsed > 0 {
			limit = int32(parsed)
		}
	}
	if rawOffset := r.URL.Query().Get("offset"); rawOffset != "" {
		if parsed, err := strconv.Atoi(rawOffset); err == nil && parsed >= 0 {
			offset = int32(parsed)
		}
	}

	items, err := h.service.List(r.Context(), wsID, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load creatives")
		return
	}
	response.JSON(w, http.StatusOK, items)
}

func (h *Handler) Generate(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}

	var req GenerateInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Malformed JSON request body")
		return
	}

	dto, err := h.service.Generate(r.Context(), wsID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrPromptRequired),
			errors.Is(err, ErrInvalidAspectRatio),
			errors.Is(err, ErrInvalidMediaType),
			errors.Is(err, ErrInvalidPreset):
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		case errors.Is(err, ErrAIUnavailable),
			errors.Is(err, ai.ErrAIDisabled),
			errors.Is(err, ErrStorageUnavailable):
			response.Error(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", err.Error())
		case errors.Is(err, ai.ErrProviderRequest):
			response.Error(w, http.StatusBadGateway, "AI_PROVIDER_ERROR", "AI generation provider failed; please retry")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to generate creative")
		}
		return
	}

	statusCode := http.StatusCreated
	if dto.Status == "generating" {
		statusCode = http.StatusAccepted
	}
	response.JSON(w, statusCode, dto)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}

	creativeID, err := uuid.Parse(chi.URLParam(r, "creativeId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_CREATIVE_ID", "Invalid creative ID")
		return
	}

	dto, err := h.service.Get(r.Context(), wsID, creativeID)
	if err != nil {
		if errors.Is(err, ErrCreativeNotFound) {
			response.Error(w, http.StatusNotFound, "CREATIVE_NOT_FOUND", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch creative")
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

	creativeID, err := uuid.Parse(chi.URLParam(r, "creativeId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_CREATIVE_ID", "Invalid creative ID")
		return
	}

	err = h.service.Delete(r.Context(), wsID, creativeID)
	if err != nil {
		switch {
		case errors.Is(err, ErrCreativeNotFound):
			response.Error(w, http.StatusNotFound, "CREATIVE_NOT_FOUND", err.Error())
		case errors.Is(err, ErrCreativeInUse):
			response.Error(w, http.StatusConflict, "CREATIVE_IN_USE", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete creative")
		}
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{"message": "Creative deleted"})
}

func (h *Handler) GetAIConfig(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}

	dto, err := h.service.GetWorkspaceAIConfig(r.Context(), wsID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load AI configuration")
		return
	}
	response.JSON(w, http.StatusOK, dto)
}

func (h *Handler) UpsertAIConfig(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}

	var req UpsertAIConfigInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Malformed JSON request body")
		return
	}

	dto, err := h.service.UpsertWorkspaceAIConfig(r.Context(), wsID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidAIProvider),
			errors.Is(err, ErrInvalidAPIKey),
			errors.Is(err, ErrInvalidModelName):
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to save AI configuration")
		}
		return
	}
	response.JSON(w, http.StatusOK, dto)
}

func (h *Handler) DeleteAIConfig(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}

	if err := h.service.DeleteWorkspaceAIConfig(r.Context(), wsID); err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to remove AI configuration")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "Workspace AI key removed; reverted to platform defaults"})
}
