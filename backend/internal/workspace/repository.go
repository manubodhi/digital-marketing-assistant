package workspace

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
)

type SQLRepository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewRepository(pool *pgxpool.Pool, queries *db.Queries) *SQLRepository {
	return &SQLRepository{
		pool:    pool,
		queries: queries,
	}
}

func (r *SQLRepository) CreateWorkspaceWithOwner(ctx context.Context, id uuid.UUID, name, slug string, ownerID uuid.UUID) (*db.Workspace, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := r.queries.WithTx(tx)

	ws, err := qtx.CreateWorkspace(ctx, db.CreateWorkspaceParams{
		ID:   database.UUIDToPgtype(id),
		Name: name,
		Slug: slug,
	})
	if err != nil {
		return nil, err
	}

	if _, err := qtx.AddWorkspaceMember(ctx, db.AddWorkspaceMemberParams{
		WorkspaceID: database.UUIDToPgtype(id),
		UserID:      database.UUIDToPgtype(ownerID),
		Role:        "owner",
	}); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &ws, nil
}

func (r *SQLRepository) GetWorkspaceByID(ctx context.Context, id uuid.UUID) (*db.Workspace, error) {
	ws, err := r.queries.GetWorkspaceByID(ctx, database.UUIDToPgtype(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &ws, nil
}

func (r *SQLRepository) GetWorkspaceBySlug(ctx context.Context, slug string) (*db.Workspace, error) {
	ws, err := r.queries.GetWorkspaceBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &ws, nil
}

func (r *SQLRepository) ListUserWorkspaces(ctx context.Context, userID uuid.UUID) ([]db.ListUserWorkspacesRow, error) {
	return r.queries.ListUserWorkspaces(ctx, database.UUIDToPgtype(userID))
}

func (r *SQLRepository) GetWorkspaceMembership(ctx context.Context, workspaceID, userID uuid.UUID) (*db.WorkspaceMember, error) {
	m, err := r.queries.GetWorkspaceMembership(ctx, db.GetWorkspaceMembershipParams{
		WorkspaceID: database.UUIDToPgtype(workspaceID),
		UserID:      database.UUIDToPgtype(userID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func (r *SQLRepository) GetWorkspaceMembershipByEmail(ctx context.Context, workspaceID uuid.UUID, email string) (*db.WorkspaceMember, error) {
	m, err := r.queries.GetWorkspaceMembershipByEmail(ctx, db.GetWorkspaceMembershipByEmailParams{
		WorkspaceID: database.UUIDToPgtype(workspaceID),
		Lower:       email,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func (r *SQLRepository) ListWorkspaceMembers(ctx context.Context, workspaceID uuid.UUID) ([]db.ListWorkspaceMembersRow, error) {
	return r.queries.ListWorkspaceMembers(ctx, database.UUIDToPgtype(workspaceID))
}

func (r *SQLRepository) UpdateWorkspaceMemberRole(ctx context.Context, workspaceID, userID uuid.UUID, role string) (*db.WorkspaceMember, error) {
	m, err := r.queries.UpdateWorkspaceMemberRole(ctx, db.UpdateWorkspaceMemberRoleParams{
		WorkspaceID: database.UUIDToPgtype(workspaceID),
		UserID:      database.UUIDToPgtype(userID),
		Role:        role,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrMemberNotFound
		}
		return nil, err
	}
	return &m, nil
}

func (r *SQLRepository) RemoveWorkspaceMember(ctx context.Context, workspaceID, userID uuid.UUID) (int64, error) {
	return r.queries.RemoveWorkspaceMember(ctx, db.RemoveWorkspaceMemberParams{
		WorkspaceID: database.UUIDToPgtype(workspaceID),
		UserID:      database.UUIDToPgtype(userID),
	})
}

func (r *SQLRepository) CreateInvitation(
	ctx context.Context,
	id, workspaceID uuid.UUID,
	email, role, tokenHash string,
	invitedBy uuid.UUID,
	expiresAt time.Time,
) (*db.WorkspaceInvitation, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := r.queries.WithTx(tx)

	if err := qtx.InvalidatePendingWorkspaceInvitations(ctx, db.InvalidatePendingWorkspaceInvitationsParams{
		WorkspaceID: database.UUIDToPgtype(workspaceID),
		Lower:       email,
	}); err != nil {
		return nil, err
	}

	inv, err := qtx.CreateWorkspaceInvitation(ctx, db.CreateWorkspaceInvitationParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
		Email:       email,
		Role:        role,
		TokenHash:   tokenHash,
		InvitedBy:   database.UUIDToPgtype(invitedBy),
		ExpiresAt:   database.TimestamptzToPgtype(expiresAt),
	})
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *SQLRepository) ListPendingInvitations(ctx context.Context, workspaceID uuid.UUID) ([]db.ListPendingWorkspaceInvitationsRow, error) {
	return r.queries.ListPendingWorkspaceInvitations(ctx, database.UUIDToPgtype(workspaceID))
}

func (r *SQLRepository) RevokeInvitation(ctx context.Context, invitationID, workspaceID uuid.UUID) (int64, error) {
	return r.queries.RevokeWorkspaceInvitation(ctx, db.RevokeWorkspaceInvitationParams{
		ID:          database.UUIDToPgtype(invitationID),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
	})
}

func (r *SQLRepository) AcceptInvitation(ctx context.Context, tokenHash string, userID uuid.UUID) (*db.Workspace, string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := r.queries.WithTx(tx)

	userEmail, err := qtx.GetUserEmailByID(ctx, database.UUIDToPgtype(userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", ErrUnauthorized
		}
		return nil, "", err
	}

	inv, err := qtx.ConsumeWorkspaceInvitation(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", ErrInvitationInvalid
		}
		return nil, "", err
	}

	if !strings.EqualFold(strings.TrimSpace(userEmail), strings.TrimSpace(inv.Email)) {
		return nil, "", ErrInvitationEmailMismatch
	}

	if _, err := qtx.AddWorkspaceMember(ctx, db.AddWorkspaceMemberParams{
		WorkspaceID: inv.WorkspaceID,
		UserID:      database.UUIDToPgtype(userID),
		Role:        inv.Role,
	}); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, "", ErrAlreadyMember
		}
		return nil, "", err
	}

	ws, err := qtx.GetWorkspaceByID(ctx, inv.WorkspaceID)
	if err != nil {
		return nil, "", err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, "", err
	}

	return &ws, inv.Role, nil
}
