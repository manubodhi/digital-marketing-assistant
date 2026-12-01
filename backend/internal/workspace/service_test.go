package workspace

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
)

type mockInviteMailer struct {
	lastInviteEmail string
	lastInviteToken string
}

func (m *mockInviteMailer) SendEmailVerification(ctx context.Context, toEmail, fullName, tok string) error {
	return nil
}

func (m *mockInviteMailer) SendPasswordReset(ctx context.Context, toEmail, fullName, tok string) error {
	return nil
}

func (m *mockInviteMailer) SendWorkspaceInvitation(ctx context.Context, toEmail, workspaceName, role, tok string) error {
	m.lastInviteEmail = toEmail
	m.lastInviteToken = tok
	return nil
}

type MockWorkspaceRepo struct {
	workspaces  map[uuid.UUID]*db.Workspace
	members     map[string]*db.WorkspaceMember // key: workspaceID:userID
	users       map[uuid.UUID]string           // userID -> email
	userNames   map[uuid.UUID]string           // userID -> fullName
	invitations map[uuid.UUID]*db.WorkspaceInvitation
}

func NewMockWorkspaceRepo() *MockWorkspaceRepo {
	return &MockWorkspaceRepo{
		workspaces:  make(map[uuid.UUID]*db.Workspace),
		members:     make(map[string]*db.WorkspaceMember),
		users:       make(map[uuid.UUID]string),
		userNames:   make(map[uuid.UUID]string),
		invitations: make(map[uuid.UUID]*db.WorkspaceInvitation),
	}
}

func (m *MockWorkspaceRepo) SeedUser(id uuid.UUID, email, fullName string) {
	m.users[id] = strings.ToLower(email)
	m.userNames[id] = fullName
}

func (m *MockWorkspaceRepo) CreateWorkspaceWithOwner(ctx context.Context, id uuid.UUID, name, slug string, ownerID uuid.UUID) (*db.Workspace, error) {
	ws := &db.Workspace{
		ID:        database.UUIDToPgtype(id),
		Name:      name,
		Slug:      slug,
		CreatedAt: pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	m.workspaces[id] = ws

	key := id.String() + ":" + ownerID.String()
	m.members[key] = &db.WorkspaceMember{
		WorkspaceID: database.UUIDToPgtype(id),
		UserID:      database.UUIDToPgtype(ownerID),
		Role:        "owner",
		JoinedAt:    pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	return ws, nil
}

func (m *MockWorkspaceRepo) GetWorkspaceByID(ctx context.Context, id uuid.UUID) (*db.Workspace, error) {
	ws, ok := m.workspaces[id]
	if !ok {
		return nil, nil
	}
	return ws, nil
}

func (m *MockWorkspaceRepo) GetWorkspaceBySlug(ctx context.Context, slug string) (*db.Workspace, error) {
	for _, ws := range m.workspaces {
		if ws.Slug == slug {
			return ws, nil
		}
	}
	return nil, nil
}

func (m *MockWorkspaceRepo) ListUserWorkspaces(ctx context.Context, userID uuid.UUID) ([]db.ListUserWorkspacesRow, error) {
	var rows []db.ListUserWorkspacesRow
	for _, member := range m.members {
		if database.PgtypeToUUID(member.UserID) == userID {
			ws := m.workspaces[database.PgtypeToUUID(member.WorkspaceID)]
			if ws != nil {
				rows = append(rows, db.ListUserWorkspacesRow{
					ID:        ws.ID,
					Name:      ws.Name,
					Slug:      ws.Slug,
					Role:      member.Role,
					CreatedAt: ws.CreatedAt,
				})
			}
		}
	}
	return rows, nil
}

func (m *MockWorkspaceRepo) GetWorkspaceMembership(ctx context.Context, workspaceID, userID uuid.UUID) (*db.WorkspaceMember, error) {
	key := workspaceID.String() + ":" + userID.String()
	member, ok := m.members[key]
	if !ok {
		return nil, nil
	}
	return member, nil
}

func (m *MockWorkspaceRepo) GetWorkspaceMembershipByEmail(ctx context.Context, workspaceID uuid.UUID, email string) (*db.WorkspaceMember, error) {
	for _, member := range m.members {
		if database.PgtypeToUUID(member.WorkspaceID) == workspaceID {
			uid := database.PgtypeToUUID(member.UserID)
			if strings.EqualFold(m.users[uid], email) {
				return &db.WorkspaceMember{
					WorkspaceID: member.WorkspaceID,
					UserID:      member.UserID,
					Role:        member.Role,
					JoinedAt:    member.JoinedAt,
				}, nil
			}
		}
	}
	return nil, nil
}

func (m *MockWorkspaceRepo) ListWorkspaceMembers(ctx context.Context, workspaceID uuid.UUID) ([]db.ListWorkspaceMembersRow, error) {
	var rows []db.ListWorkspaceMembersRow
	for _, member := range m.members {
		if database.PgtypeToUUID(member.WorkspaceID) == workspaceID {
			uid := database.PgtypeToUUID(member.UserID)
			rows = append(rows, db.ListWorkspaceMembersRow{
				UserID:   member.UserID,
				Email:    m.users[uid],
				FullName: m.userNames[uid],
				Role:     member.Role,
				JoinedAt: member.JoinedAt,
			})
		}
	}
	return rows, nil
}

func (m *MockWorkspaceRepo) UpdateWorkspaceMemberRole(ctx context.Context, workspaceID, userID uuid.UUID, role string) (*db.WorkspaceMember, error) {
	key := workspaceID.String() + ":" + userID.String()
	member, ok := m.members[key]
	if !ok {
		return nil, ErrMemberNotFound
	}
	member.Role = role
	return member, nil
}

func (m *MockWorkspaceRepo) RemoveWorkspaceMember(ctx context.Context, workspaceID, userID uuid.UUID) (int64, error) {
	key := workspaceID.String() + ":" + userID.String()
	if _, ok := m.members[key]; !ok {
		return 0, nil
	}
	delete(m.members, key)
	return 1, nil
}

func (m *MockWorkspaceRepo) CreateInvitation(
	ctx context.Context,
	id, workspaceID uuid.UUID,
	email, role, tokenHash string,
	invitedBy uuid.UUID,
	expiresAt time.Time,
) (*db.WorkspaceInvitation, error) {
	for _, inv := range m.invitations {
		if database.PgtypeToUUID(inv.WorkspaceID) == workspaceID && strings.EqualFold(inv.Email, email) && !inv.AcceptedAt.Valid && !inv.RevokedAt.Valid {
			inv.RevokedAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
		}
	}
	inv := &db.WorkspaceInvitation{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
		Email:       email,
		Role:        role,
		TokenHash:   tokenHash,
		InvitedBy:   database.UUIDToPgtype(invitedBy),
		ExpiresAt:   database.TimestamptzToPgtype(expiresAt),
		CreatedAt:   pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	m.invitations[id] = inv
	return inv, nil
}

func (m *MockWorkspaceRepo) ListPendingInvitations(ctx context.Context, workspaceID uuid.UUID) ([]db.ListPendingWorkspaceInvitationsRow, error) {
	var rows []db.ListPendingWorkspaceInvitationsRow
	for _, inv := range m.invitations {
		if database.PgtypeToUUID(inv.WorkspaceID) == workspaceID && !inv.AcceptedAt.Valid && !inv.RevokedAt.Valid && inv.ExpiresAt.Time.After(time.Now()) {
			rows = append(rows, db.ListPendingWorkspaceInvitationsRow{
				ID:          inv.ID,
				WorkspaceID: inv.WorkspaceID,
				Email:       inv.Email,
				Role:        inv.Role,
				InvitedBy:   inv.InvitedBy,
				ExpiresAt:   inv.ExpiresAt,
				CreatedAt:   inv.CreatedAt,
			})
		}
	}
	return rows, nil
}

func (m *MockWorkspaceRepo) RevokeInvitation(ctx context.Context, invitationID, workspaceID uuid.UUID) (int64, error) {
	inv, ok := m.invitations[invitationID]
	if !ok || database.PgtypeToUUID(inv.WorkspaceID) != workspaceID || inv.AcceptedAt.Valid || inv.RevokedAt.Valid {
		return 0, nil
	}
	inv.RevokedAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
	return 1, nil
}

func (m *MockWorkspaceRepo) AcceptInvitation(ctx context.Context, tokenHash string, userID uuid.UUID) (*db.Workspace, string, error) {
	userEmail, ok := m.users[userID]
	if !ok {
		return nil, "", ErrUnauthorized
	}

	var matched *db.WorkspaceInvitation
	for _, inv := range m.invitations {
		if inv.TokenHash == tokenHash && !inv.AcceptedAt.Valid && !inv.RevokedAt.Valid && inv.ExpiresAt.Time.After(time.Now()) {
			matched = inv
			break
		}
	}
	if matched == nil {
		return nil, "", ErrInvitationInvalid
	}

	if !strings.EqualFold(userEmail, matched.Email) {
		return nil, "", ErrInvitationEmailMismatch
	}

	wsID := database.PgtypeToUUID(matched.WorkspaceID)
	key := wsID.String() + ":" + userID.String()
	if _, exists := m.members[key]; exists {
		return nil, "", ErrAlreadyMember
	}

	matched.AcceptedAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
	m.members[key] = &db.WorkspaceMember{
		WorkspaceID: matched.WorkspaceID,
		UserID:      database.UUIDToPgtype(userID),
		Role:        matched.Role,
		JoinedAt:    pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}

	return m.workspaces[wsID], matched.Role, nil
}

func TestWorkspaceService_CreateWorkspace(t *testing.T) {
	repo := NewMockWorkspaceRepo()
	svc := NewService(repo, &mockInviteMailer{})

	ctx := context.Background()
	userID, _ := uuid.NewV7()

	if _, err := svc.CreateWorkspace(ctx, userID, "   ", ""); !errors.Is(err, ErrWorkspaceNameRequired) {
		t.Fatalf("expected ErrWorkspaceNameRequired, got %v", err)
	}

	ws, err := svc.CreateWorkspace(ctx, userID, "Acme Marketing", "")
	if err != nil {
		t.Fatalf("expected successful creation, got %v", err)
	}
	if ws.Slug != "acme-marketing" || ws.Role != "owner" {
		t.Errorf("unexpected workspace result: %+v", ws)
	}
}

func TestWorkspaceService_InvitationsAndAccept(t *testing.T) {
	repo := NewMockWorkspaceRepo()
	mail := &mockInviteMailer{}
	svc := NewService(repo, mail)
	ctx := context.Background()

	ownerID, _ := uuid.NewV7()
	inviteeID, _ := uuid.NewV7()
	wrongUserID, _ := uuid.NewV7()
	repo.SeedUser(ownerID, "owner@agency.com", "Owner")
	repo.SeedUser(inviteeID, "marketer@agency.com", "Marketer")
	repo.SeedUser(wrongUserID, "other@agency.com", "Other")

	ws, _ := svc.CreateWorkspace(ctx, ownerID, "Agency One", "")

	// Member role cannot invite
	if _, err := svc.InviteMember(ctx, ws.ID, ownerID, "member", "marketer@agency.com", "member"); !errors.Is(err, ErrInsufficientPermissions) {
		t.Fatalf("expected ErrInsufficientPermissions for member inviter, got %v", err)
	}

	// Owner invites marketer@agency.com
	inv, err := svc.InviteMember(ctx, ws.ID, ownerID, "owner", "marketer@agency.com", "admin")
	if err != nil {
		t.Fatalf("expected invitation success, got %v", err)
	}
	if inv.Role != "admin" || mail.lastInviteToken == "" {
		t.Fatalf("expected admin invitation and mailed token")
	}

	// Wrong user email cannot accept someone else's token
	if _, err := svc.AcceptInvitation(ctx, wrongUserID, mail.lastInviteToken); !errors.Is(err, ErrInvitationEmailMismatch) {
		t.Fatalf("expected ErrInvitationEmailMismatch, got %v", err)
	}

	// Correct invitee accepts
	joined, err := svc.AcceptInvitation(ctx, inviteeID, mail.lastInviteToken)
	if err != nil {
		t.Fatalf("expected acceptance to succeed, got %v", err)
	}
	if joined.ID != ws.ID || joined.Role != "admin" {
		t.Errorf("unexpected joined workspace: %+v", joined)
	}

	// Cannot re-use token
	if _, err := svc.AcceptInvitation(ctx, inviteeID, mail.lastInviteToken); !errors.Is(err, ErrInvitationInvalid) {
		t.Errorf("expected ErrInvitationInvalid on replay, got %v", err)
	}

	// Cannot invite already-joined member
	if _, err := svc.InviteMember(ctx, ws.ID, ownerID, "owner", "marketer@agency.com", "member"); !errors.Is(err, ErrAlreadyMember) {
		t.Errorf("expected ErrAlreadyMember, got %v", err)
	}
}

func TestWorkspaceService_RoleManagementAndRemovalRBAC(t *testing.T) {
	repo := NewMockWorkspaceRepo()
	mail := &mockInviteMailer{}
	svc := NewService(repo, mail)
	ctx := context.Background()

	ownerID, _ := uuid.NewV7()
	adminID, _ := uuid.NewV7()
	memberID, _ := uuid.NewV7()
	repo.SeedUser(ownerID, "owner@agency.com", "Owner")
	repo.SeedUser(adminID, "admin@agency.com", "Admin")
	repo.SeedUser(memberID, "member@agency.com", "Member")

	ws, _ := svc.CreateWorkspace(ctx, ownerID, "RBAC Agency", "")

	// Invite and accept admin & member
	_, _ = svc.InviteMember(ctx, ws.ID, ownerID, "owner", "admin@agency.com", "admin")
	_, _ = svc.AcceptInvitation(ctx, adminID, mail.lastInviteToken)
	_, _ = svc.InviteMember(ctx, ws.ID, ownerID, "owner", "member@agency.com", "member")
	_, _ = svc.AcceptInvitation(ctx, memberID, mail.lastInviteToken)

	// Admin cannot change roles (only owner can)
	if _, err := svc.UpdateMemberRole(ctx, ws.ID, adminID, "admin", memberID, "admin"); !errors.Is(err, ErrInsufficientPermissions) {
		t.Errorf("expected ErrInsufficientPermissions for admin role change, got %v", err)
	}

	// Owner cannot demote self or promote to 'owner'
	if _, err := svc.UpdateMemberRole(ctx, ws.ID, ownerID, "owner", ownerID, "member"); !errors.Is(err, ErrCannotModifyOwner) {
		t.Errorf("expected ErrCannotModifyOwner, got %v", err)
	}
	if _, err := svc.UpdateMemberRole(ctx, ws.ID, ownerID, "owner", memberID, "owner"); !errors.Is(err, ErrInvalidRole) {
		t.Errorf("expected ErrInvalidRole when promoting to owner, got %v", err)
	}

	// Owner promotes member -> admin
	updated, err := svc.UpdateMemberRole(ctx, ws.ID, ownerID, "owner", memberID, "admin")
	if err != nil || updated.Role != "admin" {
		t.Fatalf("expected member promoted to admin, got %+v, err=%v", updated, err)
	}

	// Admin cannot remove another admin or owner
	if err := svc.RemoveMember(ctx, ws.ID, adminID, "admin", memberID); !errors.Is(err, ErrInsufficientPermissions) {
		t.Errorf("expected ErrInsufficientPermissions removing another admin, got %v", err)
	}
	if err := svc.RemoveMember(ctx, ws.ID, adminID, "admin", ownerID); !errors.Is(err, ErrCannotModifyOwner) {
		t.Errorf("expected ErrCannotModifyOwner removing owner, got %v", err)
	}

	// Owner removes admin
	if err := svc.RemoveMember(ctx, ws.ID, ownerID, "owner", memberID); err != nil {
		t.Fatalf("expected owner removal to succeed, got %v", err)
	}
}

func TestWorkspaceService_RevokeInvitation(t *testing.T) {
	repo := NewMockWorkspaceRepo()
	mail := &mockInviteMailer{}
	svc := NewService(repo, mail)
	ctx := context.Background()

	ownerID, _ := uuid.NewV7()
	repo.SeedUser(ownerID, "owner@agency.com", "Owner")
	ws, _ := svc.CreateWorkspace(ctx, ownerID, "Revoke Agency", "")

	inv, _ := svc.InviteMember(ctx, ws.ID, ownerID, "owner", "temp@agency.com", "member")
	pending, _ := svc.ListPendingInvitations(ctx, ws.ID, "owner")
	if len(pending) != 1 {
		t.Fatalf("expected 1 pending invitation, got %d", len(pending))
	}

	if err := svc.RevokeInvitation(ctx, ws.ID, inv.ID, "owner"); err != nil {
		t.Fatalf("expected revoke to succeed, got %v", err)
	}

	pendingAfter, _ := svc.ListPendingInvitations(ctx, ws.ID, "owner")
	if len(pendingAfter) != 0 {
		t.Errorf("expected 0 pending invitations after revoke, got %d", len(pendingAfter))
	}
}
