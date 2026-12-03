package brandkit

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/middleware"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/response"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/storage"
)

const maxJSONBodyBytes = 64 << 10 // 64 KB

type Handler struct {
	service        *Service
	maxUploadBytes int64
}

func NewHandler(service *Service, maxUploadBytes int64) *Handler {
	if maxUploadBytes <= 0 {
		maxUploadBytes = 5 * 1024 * 1024
	}
	return &Handler{
		service:        service,
		maxUploadBytes: maxUploadBytes,
	}
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	workspaceID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusBadRequest, "MISSING_TENANT_ID", "Workspace ID is required")
		return
	}

	kit, err := h.service.Get(r.Context(), workspaceID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load brand kit")
		return
	}

	response.JSON(w, http.StatusOK, kit)
}

func (h *Handler) Upsert(w http.ResponseWriter, r *http.Request) {
	workspaceID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusBadRequest, "MISSING_TENANT_ID", "Workspace ID is required")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	var req UpsertInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST", "Failed to parse request body")
		return
	}

	kit, err := h.service.Upsert(r.Context(), workspaceID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrBrandNameRequired),
			errors.Is(err, ErrInvalidIndustry),
			errors.Is(err, ErrInvalidBrandVoice),
			errors.Is(err, ErrInvalidHexColor),
			errors.Is(err, ErrInvalidFontName),
			errors.Is(err, ErrInvalidLogoURL):
			response.Error(w, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to save brand kit")
		}
		return
	}

	response.JSON(w, http.StatusOK, kit)
}

func (h *Handler) UploadLogo(w http.ResponseWriter, r *http.Request) {
	workspaceID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusBadRequest, "MISSING_TENANT_ID", "Workspace ID is required")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, h.maxUploadBytes+maxJSONBodyBytes)
	if err := r.ParseMultipartForm(h.maxUploadBytes); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_UPLOAD", "Multipart upload is invalid or exceeds maximum size")
		return
	}

	file, _, err := r.FormFile("logo")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "MISSING_LOGO_FILE", "Form field 'logo' is required")
		return
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(io.LimitReader(file, h.maxUploadBytes+1))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_UPLOAD", "Failed to read uploaded file")
		return
	}

	res, err := h.service.UploadLogo(r.Context(), workspaceID, data)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrEmptyFile),
			errors.Is(err, storage.ErrFileTooLarge),
			errors.Is(err, storage.ErrUnsupportedMedia):
			response.Error(w, http.StatusBadRequest, "INVALID_MEDIA_FILE", err.Error())
		case errors.Is(err, ErrStorageUnavailable):
			response.Error(w, http.StatusServiceUnavailable, "STORAGE_UNAVAILABLE", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to upload brand logo")
		}
		return
	}

	response.JSON(w, http.StatusOK, res)
}
