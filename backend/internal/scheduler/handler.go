package scheduler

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
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load scheduled posts")
		return
	}
	response.JSON(w, http.StatusOK, items)
}

func (h *Handler) Schedule(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}

	var req ScheduleInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32*1024)).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Malformed JSON request body")
		return
	}

	dto, err := h.service.Schedule(r.Context(), wsID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCreativeID),
			errors.Is(err, ErrCreativeNotReady),
			errors.Is(err, ErrInvalidPlatforms),
			errors.Is(err, ErrInvalidScheduledTime),
			errors.Is(err, ErrInvalidSocialAccount):
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to schedule post")
		}
		return
	}
	response.JSON(w, http.StatusCreated, dto)
}

func (h *Handler) UpdateSchedule(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	postID, err := uuid.Parse(chi.URLParam(r, "postId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_POST_ID", "Invalid post ID")
		return
	}

	var req UpdateScheduleInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32*1024)).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Malformed JSON request body")
		return
	}

	dto, err := h.service.UpdateSchedule(r.Context(), wsID, postID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrPostNotFound):
			response.Error(w, http.StatusNotFound, "POST_NOT_FOUND", err.Error())
		case errors.Is(err, ErrPostNotEditable),
			errors.Is(err, ErrInvalidPlatforms),
			errors.Is(err, ErrInvalidScheduledTime):
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update scheduled post")
		}
		return
	}
	response.JSON(w, http.StatusOK, dto)
}

func (h *Handler) PublishNow(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	postID, err := uuid.Parse(chi.URLParam(r, "postId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_POST_ID", "Invalid post ID")
		return
	}

	dto, err := h.service.PublishNow(r.Context(), wsID, postID)
	if err != nil {
		switch {
		case errors.Is(err, ErrPostNotFound):
			response.Error(w, http.StatusNotFound, "POST_NOT_FOUND", err.Error())
		case errors.Is(err, ErrPostNotEditable):
			response.Error(w, http.StatusConflict, "POST_NOT_PUBLISHABLE", err.Error())
		case errors.Is(err, ErrPublisherUnavailable):
			response.Error(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to publish scheduled post")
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
	postID, err := uuid.Parse(chi.URLParam(r, "postId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_POST_ID", "Invalid post ID")
		return
	}

	if err := h.service.Delete(r.Context(), wsID, postID); err != nil {
		if errors.Is(err, ErrPostNotFound) {
			response.Error(w, http.StatusNotFound, "POST_NOT_FOUND", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete scheduled post")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "Scheduled post deleted"})
}
