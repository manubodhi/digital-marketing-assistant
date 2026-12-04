package connections

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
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
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load connected accounts")
		return
	}
	response.JSON(w, http.StatusOK, items)
}

func (h *Handler) Connect(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}

	var req ConnectInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32*1024)).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Malformed JSON request body")
		return
	}

	dto, err := h.service.Connect(r.Context(), wsID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidPlatform),
			errors.Is(err, ErrAccountIDRequired),
			errors.Is(err, ErrInvalidAccessToken):
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to connect account")
		}
		return
	}
	response.JSON(w, http.StatusCreated, dto)
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	connID, err := uuid.Parse(chi.URLParam(r, "connectionId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_CONNECTION_ID", "Invalid connection ID")
		return
	}

	var req RefreshInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Malformed JSON request body")
		return
	}

	dto, err := h.service.Refresh(r.Context(), wsID, connID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidAccessToken):
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		case errors.Is(err, ErrConnectionNotFound):
			response.Error(w, http.StatusNotFound, "CONNECTION_NOT_FOUND", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to refresh token")
		}
		return
	}
	response.JSON(w, http.StatusOK, dto)
}

func (h *Handler) Disconnect(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	connID, err := uuid.Parse(chi.URLParam(r, "connectionId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_CONNECTION_ID", "Invalid connection ID")
		return
	}

	if err := h.service.Disconnect(r.Context(), wsID, connID); err != nil {
		if errors.Is(err, ErrConnectionNotFound) {
			response.Error(w, http.StatusNotFound, "CONNECTION_NOT_FOUND", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to disconnect account")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "Account disconnected"})
}
