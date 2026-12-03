package workspace

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/mailer"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/token"
)

const invitationTTL = 7 * 24 * time.Hour

var (
	ErrWorkspaceNotFound       = errors.New("workspace not found")
	ErrWorkspaceNameRequired   = errors.New("workspace name is required")
	ErrInvalidSlug             = errors.New("invalid workspace slug")
	ErrUnauthorized            = errors.New("unauthorized to access this workspace")
	ErrInsufficientPermissions = errors.New("insufficient permissions for this operation")
	ErrInvalidInviteEmail      = errors.New("invalid email address")
	ErrInvalidRole             = errors.New("role must be 'admin' or 'member'")
	ErrAlreadyMember           = errors.New("user is already a member of this workspace")
	ErrMemberNotFound          = errors.New("workspace member not found")
	ErrCannotModifyOwner       = errors.New("cannot modify or remove workspace owner")
	ErrInvitationNotFound      = errors.New("invitation not found")
	ErrInvitationInvalid       = errors.New("invitation is invalid, revoked, or expired")
	ErrInvitationEmailMismatch = errors.New("signed-in account email does not match the invitation email")
)

type WorkspaceDTO struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Role      string    `json:"role"`
	CreatedAt string    `json:"createdAt"`
}

type MemberDTO struct {
	UserID   uuid.UUID `json:"userId"`
	Email    string    `json:"email"`
	FullName string    `json:"fullName"`
	Role     string    `json:"role"`
	JoinedAt string    `json:"joinedAt"`
}

type InvitationDTO struct {
	ID          uuid.UUID `json:"id"`
	WorkspaceID uuid.UUID `json:"workspaceId"`
	Email       string    `json:"email"`
	Role        string    `json:"role"`
	ExpiresAt   string    `json:"expiresAt"`
	CreatedAt   string    `json:"createdAt"`
}

type Repository interface {
	CreateWorkspaceWithOwner(ctx context.Context, id uuid.UUID, name, slug string, ownerID uuid.UUID) (*db.Workspace, error)
	GetWorkspaceByID(ctx context.Context, id uuid.UUID) (*db.Workspace, error)
	GetWorkspaceBySlug(ctx context.Context, slug string) (*db.Workspace, error)
	ListUserWorkspaces(ctx context.Context, userID uuid.UUID) ([]db.ListUserWorkspacesRow, error)
	GetWorkspaceMembership(ctx context.Context, workspaceID, userID uuid.UUID) (*db.WorkspaceMember, error)
	GetWorkspaceMembershipByEmail(ctx context.Context, workspaceID uuid.UUID, email string) (*db.WorkspaceMember, error)

	ListWorkspaceMembers(ctx context.Context, workspaceID uuid.UUID) ([]db.ListWorkspaceMembersRow, error)
	UpdateWorkspaceMemberRole(ctx context.Context, workspaceID, userID uuid.UUID, role string) (*db.WorkspaceMember, error)
	RemoveWorkspaceMember(ctx context.Context, workspaceID, userID uuid.UUID) (int64, error)

	CreateInvitation(ctx context.Context, id, workspaceID uuid.UUID, email, role, tokenHash string, invitedBy uuid.UUID, expiresAt time.Time) (*db.WorkspaceInvitation, error)
	ListPendingInvitations(ctx context.Context, workspaceID uuid.UUID) ([]db.ListPendingWorkspaceInvitationsRow, error)
	RevokeInvitation(ctx context.Context, invitationID, workspaceID uuid.UUID) (int64, error)
	AcceptInvitation(ctx context.Context, tokenHash string, userID uuid.UUID) (*db.Workspace, string, error)
}

type Service struct {
	repo   Repository
	mailer mailer.Sender
}

func NewService(repo Repository, mailerSender mailer.Sender) *Service {
	return &Service{
		repo:   repo,
		mailer: mailerSender,
	}
}

var nonAlphaNum = regexp.MustCompile(`[^a-z0-9]+`)

func Slugify(name string) string {
	slug := strings.ToLower(strings.TrimSpace(name))
	slug = nonAlphaNum.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")
	if slug == "" {
		slug = "workspace"
	}
	return slug
}

func (s *Service) CreateWorkspace(ctx context.Context, userID uuid.UUID, name, customSlug string) (*WorkspaceDTO, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrWorkspaceNameRequired
	}

	slug := customSlug
	if slug == "" {
		slug = Slugify(name)
	} else {
		slug = Slugify(slug)
	}

	existing, err := s.repo.GetWorkspaceBySlug(ctx, slug)
	if err != nil {
		return nil, fmt.Errorf("failed to check workspace slug: %w", err)
	}
	if existing != nil {
		slug = fmt.Sprintf("%s-%s", slug, uuid.New().String()[:6])
	}

	workspaceID, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("failed to generate workspace uuid: %w", err)
	}

	ws, err := s.repo.CreateWorkspaceWithOwner(ctx, workspaceID, name, slug, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to create workspace: %w", err)
	}

	return &WorkspaceDTO{
		ID:        workspaceID,
		Name:      ws.Name,
		Slug:      ws.Slug,
		Role:      "owner",
		CreatedAt: ws.CreatedAt.Time.UTC().Format(time.RFC3339),
	}, nil
}

func (s *Service) ListUserWorkspaces(ctx context.Context, userID uuid.UUID) ([]WorkspaceDTO, error) {
	rows, err := s.repo.ListUserWorkspaces(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list workspaces: %w", err)
	}

	result := make([]WorkspaceDTO, 0, len(rows))
	for _, r := range rows {
		result = append(result, WorkspaceDTO{
			ID:        database.PgtypeToUUID(r.ID),
			Name:      r.Name,
			Slug:      r.Slug,
			Role:      r.Role,
			CreatedAt: r.CreatedAt.Time.UTC().Format(time.RFC3339),
		})
	}

	return result, nil
}

func (s *Service) VerifyMembership(ctx context.Context, workspaceID, userID uuid.UUID) (string, error) {
	member, err := s.repo.GetWorkspaceMembership(ctx, workspaceID, userID)
	if err != nil || member == nil {
		return "", ErrUnauthorized
	}
	return member.Role, nil
}

func (s *Service) ListMembers(ctx context.Context, workspaceID uuid.UUID) ([]MemberDTO, error) {
	rows, err := s.repo.ListWorkspaceMembers(ctx, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to list workspace members: %w", err)
	}

	result := make([]MemberDTO, 0, len(rows))
	for _, r := range rows {
		result = append(result, MemberDTO{
			UserID:   database.PgtypeToUUID(r.UserID),
			Email:    r.Email,
			FullName: r.FullName,
			Role:     r.Role,
			JoinedAt: r.JoinedAt.Time.UTC().Format(time.RFC3339),
		})
	}
	return result, nil
}

func (s *Service) UpdateMemberRole(ctx context.Context, workspaceID, actorID uuid.UUID, actorRole string, targetUserID uuid.UUID, newRole string) (*MemberDTO, error) {
	if actorRole != "owner" {
		return nil, ErrInsufficientPermissions
	}
	if newRole != "admin" && newRole != "member" {
		return nil, ErrInvalidRole
	}

	target, err := s.repo.GetWorkspaceMembership(ctx, workspaceID, targetUserID)
	if err != nil {
		return nil, fmt.Errorf("failed to load target member: %w", err)
	}
	if target == nil {
		return nil, ErrMemberNotFound
	}
	if target.Role == "owner" || actorID == targetUserID {
		return nil, ErrCannotModifyOwner
	}

	updated, err := s.repo.UpdateWorkspaceMemberRole(ctx, workspaceID, targetUserID, newRole)
	if err != nil {
		return nil, err
	}

	// Load full member projection for DTO
	members, err := s.ListMembers(ctx, workspaceID)
	if err == nil {
		for _, m := range members {
			if m.UserID == targetUserID {
				return &m, nil
			}
		}
	}

	return &MemberDTO{
		UserID:   targetUserID,
		Role:     updated.Role,
		JoinedAt: updated.JoinedAt.Time.UTC().Format(time.RFC3339),
	}, nil
}

func (s *Service) RemoveMember(ctx context.Context, workspaceID, actorID uuid.UUID, actorRole string, targetUserID uuid.UUID) error {
	if actorRole != "owner" && actorRole != "admin" {
		return ErrInsufficientPermissions
	}

	target, err := s.repo.GetWorkspaceMembership(ctx, workspaceID, targetUserID)
	if err != nil {
		return fmt.Errorf("failed to load target member: %w", err)
	}
	if target == nil {
		return ErrMemberNotFound
	}
	if target.Role == "owner" {
		return ErrCannotModifyOwner
	}
	if actorRole == "admin" && target.Role == "admin" && actorID != targetUserID {
		return ErrInsufficientPermissions
	}

	rows, err := s.repo.RemoveWorkspaceMember(ctx, workspaceID, targetUserID)
	if err != nil {
		return fmt.Errorf("failed to remove member: %w", err)
	}
	if rows == 0 {
		return ErrMemberNotFound
	}
	return nil
}

func (s *Service) InviteMember(ctx context.Context, workspaceID, inviterID uuid.UUID, actorRole, email, role string) (*InvitationDTO, error) {
	if actorRole != "owner" && actorRole != "admin" {
		return nil, ErrInsufficientPermissions
	}

	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || len(email) > 255 || !strings.Contains(email, "@") {
		return nil, ErrInvalidInviteEmail
	}
	if role != "admin" && role != "member" {
		return nil, ErrInvalidRole
	}

	existingMember, err := s.repo.GetWorkspaceMembershipByEmail(ctx, workspaceID, email)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing membership: %w", err)
	}
	if existingMember != nil {
		return nil, ErrAlreadyMember
	}

	ws, err := s.repo.GetWorkspaceByID(ctx, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to load workspace: %w", err)
	}
	if ws == nil {
		return nil, ErrWorkspaceNotFound
	}

	rawToken, tokenHash, err := token.GenerateOpaqueToken()
	if err != nil {
		return nil, err
	}
	inviteID, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("failed to generate invitation uuid: %w", err)
	}

	expiresAt := time.Now().UTC().Add(invitationTTL)
	inv, err := s.repo.CreateInvitation(ctx, inviteID, workspaceID, email, role, tokenHash, inviterID, expiresAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create invitation: %w", err)
	}

	if s.mailer != nil {
		_ = s.mailer.SendWorkspaceInvitation(ctx, email, ws.Name, role, rawToken)
	}

	return &InvitationDTO{
		ID:          inviteID,
		WorkspaceID: workspaceID,
		Email:       inv.Email,
		Role:        inv.Role,
		ExpiresAt:   inv.ExpiresAt.Time.UTC().Format(time.RFC3339),
		CreatedAt:   inv.CreatedAt.Time.UTC().Format(time.RFC3339),
	}, nil
}

func (s *Service) ListPendingInvitations(ctx context.Context, workspaceID uuid.UUID, actorRole string) ([]InvitationDTO, error) {
	if actorRole != "owner" && actorRole != "admin" {
		return nil, ErrInsufficientPermissions
	}

	rows, err := s.repo.ListPendingInvitations(ctx, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to list invitations: %w", err)
	}

	result := make([]InvitationDTO, 0, len(rows))
	for _, r := range rows {
		result = append(result, InvitationDTO{
			ID:          database.PgtypeToUUID(r.ID),
			WorkspaceID: database.PgtypeToUUID(r.WorkspaceID),
			Email:       r.Email,
			Role:        r.Role,
			ExpiresAt:   r.ExpiresAt.Time.UTC().Format(time.RFC3339),
			CreatedAt:   r.CreatedAt.Time.UTC().Format(time.RFC3339),
		})
	}
	return result, nil
}

func (s *Service) RevokeInvitation(ctx context.Context, workspaceID, invitationID uuid.UUID, actorRole string) error {
	if actorRole != "owner" && actorRole != "admin" {
		return ErrInsufficientPermissions
	}

	rows, err := s.repo.RevokeInvitation(ctx, invitationID, workspaceID)
	if err != nil {
		return fmt.Errorf("failed to revoke invitation: %w", err)
	}
	if rows == 0 {
		return ErrInvitationNotFound
	}
	return nil
}

func (s *Service) AcceptInvitation(ctx context.Context, userID uuid.UUID, rawToken string) (*WorkspaceDTO, error) {
	if strings.TrimSpace(rawToken) == "" {
		return nil, ErrInvitationInvalid
	}

	ws, role, err := s.repo.AcceptInvitation(ctx, token.HashToken(rawToken), userID)
	if err != nil {
		return nil, err
	}

	return &WorkspaceDTO{
		ID:        database.PgtypeToUUID(ws.ID),
		Name:      ws.Name,
		Slug:      ws.Slug,
		Role:      role,
		CreatedAt: ws.CreatedAt.Time.UTC().Format(time.RFC3339),
	}, nil
}
