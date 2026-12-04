package analytics

import (
	"errors"
	"net/http"
	"strconv"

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

func (h *Handler) GetOverview(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	days := 30
	if rawDays := r.URL.Query().Get("days"); rawDays != "" {
		if parsed, err := strconv.Atoi(rawDays); err == nil {
			days = parsed
		}
	}
	channel := r.URL.Query().Get("channel")

	dto, err := h.service.GetOverview(r.Context(), wsID, days, channel)
	if err != nil {
		if errors.Is(err, ErrInvalidChannel) {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load analytics overview")
		return
	}
	response.JSON(w, http.StatusOK, dto)
}

func (h *Handler) Sync(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	created, err := h.service.SyncWorkspaceMetrics(r.Context(), wsID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to sync analytics")
		return
	}
	response.JSON(w, http.StatusOK, map[string]int{"recommendationsCreated": created})
}

func (h *Handler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	days := 30
	if rawDays := r.URL.Query().Get("days"); rawDays != "" {
		if parsed, err := strconv.Atoi(rawDays); err == nil {
			days = parsed
		}
	}
	channel := r.URL.Query().Get("channel")

	csvBytes, err := h.service.ExportReportCSV(r.Context(), wsID, days, channel)
	if err != nil {
		if errors.Is(err, ErrInvalidChannel) {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to export analytics report")
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="analytics-report.csv"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(csvBytes)
}

func (h *Handler) ApproveRecommendation(w http.ResponseWriter, r *http.Request) {
	h.resolveRecommendation(w, r, "approve")
}

func (h *Handler) DismissRecommendation(w http.ResponseWriter, r *http.Request) {
	h.resolveRecommendation(w, r, "dismiss")
}

func (h *Handler) resolveRecommendation(w http.ResponseWriter, r *http.Request, action string) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	recID, err := uuid.Parse(chi.URLParam(r, "recommendationId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_RECOMMENDATION_ID", "Invalid recommendation ID")
		return
	}
	dto, err := h.service.ResolveRecommendation(r.Context(), wsID, recID, action)
	if err != nil {
		if errors.Is(err, ErrRecommendationNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update recommendation")
		return
	}
	response.JSON(w, http.StatusOK, dto)
}
