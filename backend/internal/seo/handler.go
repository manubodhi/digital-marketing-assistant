package seo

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

func (h *Handler) ListKeywords(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	items, err := h.service.ListKeywords(r.Context(), wsID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load keywords")
		return
	}
	response.JSON(w, http.StatusOK, items)
}

func (h *Handler) ScoutKeywords(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	var req ScoutKeywordsInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Malformed JSON request body")
		return
	}
	items, err := h.service.ScoutKeywords(r.Context(), wsID, req)
	if err != nil {
		if errors.Is(err, ErrSeedTopicRequired) {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to scout keywords")
		return
	}
	response.JSON(w, http.StatusCreated, items)
}

func (h *Handler) DeleteKeyword(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	kwID, err := uuid.Parse(chi.URLParam(r, "keywordId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_KEYWORD_ID", "Invalid keyword ID")
		return
	}
	if err := h.service.DeleteKeyword(r.Context(), wsID, kwID); err != nil {
		if errors.Is(err, ErrKeywordNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete keyword")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *Handler) ListArticles(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	items, err := h.service.ListArticles(r.Context(), wsID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load articles")
		return
	}
	response.JSON(w, http.StatusOK, items)
}

func (h *Handler) GetArticle(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	artID, err := uuid.Parse(chi.URLParam(r, "articleId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ARTICLE_ID", "Invalid article ID")
		return
	}
	dto, err := h.service.GetArticle(r.Context(), wsID, artID)
	if err != nil {
		if errors.Is(err, ErrArticleNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load article")
		return
	}
	response.JSON(w, http.StatusOK, dto)
}

func (h *Handler) GenerateArticle(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	var req GenerateArticleInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Malformed JSON request body")
		return
	}
	dto, err := h.service.GenerateArticle(r.Context(), wsID, req)
	if err != nil {
		if errors.Is(err, ErrTargetKeywordReq) {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to generate article")
		return
	}
	response.JSON(w, http.StatusCreated, dto)
}

func (h *Handler) UpdateArticle(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	artID, err := uuid.Parse(chi.URLParam(r, "articleId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ARTICLE_ID", "Invalid article ID")
		return
	}
	var req UpdateArticleInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256*1024)).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Malformed JSON request body")
		return
	}
	dto, err := h.service.UpdateArticle(r.Context(), wsID, artID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrArticleTitleRequired), errors.Is(err, ErrInvalidArticleStatus):
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		case errors.Is(err, ErrArticleNotFound):
			response.Error(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update article")
		}
		return
	}
	response.JSON(w, http.StatusOK, dto)
}

func (h *Handler) DeleteArticle(w http.ResponseWriter, r *http.Request) {
	wsID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Workspace context required")
		return
	}
	artID, err := uuid.Parse(chi.URLParam(r, "articleId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ARTICLE_ID", "Invalid article ID")
		return
	}
	if err := h.service.DeleteArticle(r.Context(), wsID, artID); err != nil {
		if errors.Is(err, ErrArticleNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete article")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
