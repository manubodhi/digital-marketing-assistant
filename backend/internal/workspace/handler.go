package workspace

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/middleware"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/response"
)

const maxWorkspaceBodyBytes = 64 << 10 // 64 KB

type CreateWorkspaceRequest struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type CreateInvitationRequest struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}

type UpdateMemberRoleRequest struct {
	Role string `json:"role"`
}

type AcceptInvitationRequest struct {
	Token string `json:"token"`
}

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateWorkspace(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxWorkspaceBodyBytes)

	var req CreateWorkspaceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST", "Failed to parse request body")
		return
	}

	ws, err := h.service.CreateWorkspace(r.Context(), userID, req.Name, req.Slug)
	if err != nil {
		if errors.Is(err, ErrWorkspaceNameRequired) {
			response.Error(w, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create workspace")
		return
	}

	response.JSON(w, http.StatusCreated, ws)
}

func (h *Handler) ListWorkspaces(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}

	list, err := h.service.ListUserWorkspaces(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve workspaces")
		return
	}

	response.JSON(w, http.StatusOK, list)
}

func (h *Handler) ListMembers(w http.ResponseWriter, r *http.Request) {
	workspaceID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusBadRequest, "MISSING_TENANT", "Workspace context is required")
		return
	}

	members, err := h.service.ListMembers(r.Context(), workspaceID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list workspace members")
		return
	}

	response.JSON(w, http.StatusOK, members)
}

func (h *Handler) UpdateMemberRole(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}
	workspaceID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusBadRequest, "MISSING_TENANT", "Workspace context is required")
		return
	}
	actorRole, _ := middleware.GetTenantRole(r.Context())

	targetID, err := uuid.Parse(chi.URLParam(r, "memberId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_MEMBER_ID", "Invalid member UUID")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxWorkspaceBodyBytes)

	var req UpdateMemberRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST", "Failed to parse request body")
		return
	}

	member, err := h.service.UpdateMemberRole(r.Context(), workspaceID, userID, actorRole, targetID, req.Role)
	if err != nil {
		switch {
		case errors.Is(err, ErrInsufficientPermissions), errors.Is(err, ErrCannotModifyOwner):
			response.Error(w, http.StatusForbidden, "FORBIDDEN", err.Error())
		case errors.Is(err, ErrMemberNotFound):
			response.Error(w, http.StatusNotFound, "MEMBER_NOT_FOUND", err.Error())
		case errors.Is(err, ErrInvalidRole):
			response.Error(w, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update member role")
		}
		return
	}

	response.JSON(w, http.StatusOK, member)
}

func (h *Handler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}
	workspaceID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusBadRequest, "MISSING_TENANT", "Workspace context is required")
		return
	}
	actorRole, _ := middleware.GetTenantRole(r.Context())

	targetID, err := uuid.Parse(chi.URLParam(r, "memberId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_MEMBER_ID", "Invalid member UUID")
		return
	}

	if err := h.service.RemoveMember(r.Context(), workspaceID, userID, actorRole, targetID); err != nil {
		switch {
		case errors.Is(err, ErrInsufficientPermissions), errors.Is(err, ErrCannotModifyOwner):
			response.Error(w, http.StatusForbidden, "FORBIDDEN", err.Error())
		case errors.Is(err, ErrMemberNotFound):
			response.Error(w, http.StatusNotFound, "MEMBER_NOT_FOUND", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to remove member")
		}
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{
		"message": "Member removed successfully",
	})
}

func (h *Handler) CreateInvitation(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}
	workspaceID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusBadRequest, "MISSING_TENANT", "Workspace context is required")
		return
	}
	actorRole, _ := middleware.GetTenantRole(r.Context())

	r.Body = http.MaxBytesReader(w, r.Body, maxWorkspaceBodyBytes)

	var req CreateInvitationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST", "Failed to parse request body")
		return
	}

	inv, err := h.service.InviteMember(r.Context(), workspaceID, userID, actorRole, req.Email, req.Role)
	if err != nil {
		switch {
		case errors.Is(err, ErrInsufficientPermissions):
			response.Error(w, http.StatusForbidden, "FORBIDDEN", err.Error())
		case errors.Is(err, ErrAlreadyMember):
			response.Error(w, http.StatusConflict, "ALREADY_MEMBER", err.Error())
		case errors.Is(err, ErrInvalidInviteEmail), errors.Is(err, ErrInvalidRole):
			response.Error(w, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		case errors.Is(err, ErrWorkspaceNotFound):
			response.Error(w, http.StatusNotFound, "WORKSPACE_NOT_FOUND", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create invitation")
		}
		return
	}

	response.JSON(w, http.StatusCreated, inv)
}

func (h *Handler) ListInvitations(w http.ResponseWriter, r *http.Request) {
	workspaceID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusBadRequest, "MISSING_TENANT", "Workspace context is required")
		return
	}
	actorRole, _ := middleware.GetTenantRole(r.Context())

	list, err := h.service.ListPendingInvitations(r.Context(), workspaceID, actorRole)
	if err != nil {
		if errors.Is(err, ErrInsufficientPermissions) {
			response.Error(w, http.StatusForbidden, "FORBIDDEN", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list invitations")
		return
	}

	response.JSON(w, http.StatusOK, list)
}

func (h *Handler) RevokeInvitation(w http.ResponseWriter, r *http.Request) {
	workspaceID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		response.Error(w, http.StatusBadRequest, "MISSING_TENANT", "Workspace context is required")
		return
	}
	actorRole, _ := middleware.GetTenantRole(r.Context())

	invID, err := uuid.Parse(chi.URLParam(r, "invitationId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_INVITATION_ID", "Invalid invitation UUID")
		return
	}

	if err := h.service.RevokeInvitation(r.Context(), workspaceID, invID, actorRole); err != nil {
		switch {
		case errors.Is(err, ErrInsufficientPermissions):
			response.Error(w, http.StatusForbidden, "FORBIDDEN", err.Error())
		case errors.Is(err, ErrInvitationNotFound):
			response.Error(w, http.StatusNotFound, "INVITATION_NOT_FOUND", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to revoke invitation")
		}
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{
		"message": "Invitation revoked successfully",
	})
}

func (h *Handler) AcceptInvitation(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxWorkspaceBodyBytes)

	var req AcceptInvitationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST", "Failed to parse request body")
		return
	}

	ws, err := h.service.AcceptInvitation(r.Context(), userID, req.Token)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvitationEmailMismatch):
			response.Error(w, http.StatusForbidden, "INVITATION_EMAIL_MISMATCH", err.Error())
		case errors.Is(err, ErrInvitationInvalid):
			response.Error(w, http.StatusBadRequest, "INVALID_INVITATION", err.Error())
		case errors.Is(err, ErrAlreadyMember):
			response.Error(w, http.StatusConflict, "ALREADY_MEMBER", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to accept invitation")
		}
		return
	}

	response.JSON(w, http.StatusOK, ws)
}
