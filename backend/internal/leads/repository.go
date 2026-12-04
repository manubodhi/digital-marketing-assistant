package leads

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
)

type Repository interface {
	ListLeads(ctx context.Context, workspaceID uuid.UUID, status, source, search string) ([]db.Lead, error)
	GetLeadByID(ctx context.Context, id, workspaceID uuid.UUID) (*db.Lead, error)
	GetLeadByExternalID(ctx context.Context, workspaceID uuid.UUID, source, externalLeadID string) (*db.Lead, error)
	CreateLead(ctx context.Context, params db.CreateLeadParams) (*db.Lead, error)
	UpdateLead(ctx context.Context, params db.UpdateLeadParams) (*db.Lead, error)
	DeleteLead(ctx context.Context, id, workspaceID uuid.UUID) (int64, error)
	ListLeadActivities(ctx context.Context, leadID, workspaceID uuid.UUID) ([]db.LeadActivity, error)
	CreateLeadActivity(ctx context.Context, params db.CreateLeadActivityParams) (*db.LeadActivity, error)
	GetWhatsAppAutoReply(ctx context.Context, workspaceID uuid.UUID) (*db.WhatsappAutoReply, error)
	UpsertWhatsAppAutoReply(ctx context.Context, params db.UpsertWhatsAppAutoReplyParams) (*db.WhatsappAutoReply, error)
	FindConnectedAccountByPlatformAccountID(ctx context.Context, platform, accountID string) (*db.SocialAccount, error)
	GetWebhookEventByExternalID(ctx context.Context, provider, externalEventID string) (*db.WebhookEvent, error)
	CreateWebhookEvent(ctx context.Context, params db.CreateWebhookEventParams) (*db.WebhookEvent, error)
}

type pgRepository struct {
	q db.Querier
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &pgRepository{q: db.New(pool)}
}

func (r *pgRepository) ListLeads(ctx context.Context, workspaceID uuid.UUID, status, source, search string) ([]db.Lead, error) {
	return r.q.ListLeadsByWorkspace(ctx, db.ListLeadsByWorkspaceParams{
		WorkspaceID: database.UUIDToPgtype(workspaceID),
		Column2:     status,
		Column3:     source,
		Column4:     search,
	})
}

func (r *pgRepository) GetLeadByID(ctx context.Context, id, workspaceID uuid.UUID) (*db.Lead, error) {
	row, err := r.q.GetLeadByID(ctx, db.GetLeadByIDParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLeadNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) GetLeadByExternalID(ctx context.Context, workspaceID uuid.UUID, source, externalLeadID string) (*db.Lead, error) {
	row, err := r.q.GetLeadByExternalID(ctx, db.GetLeadByExternalIDParams{
		WorkspaceID:    database.UUIDToPgtype(workspaceID),
		Source:         source,
		ExternalLeadID: externalLeadID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLeadNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) CreateLead(ctx context.Context, params db.CreateLeadParams) (*db.Lead, error) {
	row, err := r.q.CreateLead(ctx, params)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) UpdateLead(ctx context.Context, params db.UpdateLeadParams) (*db.Lead, error) {
	row, err := r.q.UpdateLead(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLeadNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) DeleteLead(ctx context.Context, id, workspaceID uuid.UUID) (int64, error) {
	return r.q.DeleteLead(ctx, db.DeleteLeadParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
	})
}

func (r *pgRepository) ListLeadActivities(ctx context.Context, leadID, workspaceID uuid.UUID) ([]db.LeadActivity, error) {
	return r.q.ListLeadActivities(ctx, db.ListLeadActivitiesParams{
		LeadID:      database.UUIDToPgtype(leadID),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
	})
}

func (r *pgRepository) CreateLeadActivity(ctx context.Context, params db.CreateLeadActivityParams) (*db.LeadActivity, error) {
	row, err := r.q.CreateLeadActivity(ctx, params)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) GetWhatsAppAutoReply(ctx context.Context, workspaceID uuid.UUID) (*db.WhatsappAutoReply, error) {
	row, err := r.q.GetWhatsAppAutoReply(ctx, database.UUIDToPgtype(workspaceID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) UpsertWhatsAppAutoReply(ctx context.Context, params db.UpsertWhatsAppAutoReplyParams) (*db.WhatsappAutoReply, error) {
	row, err := r.q.UpsertWhatsAppAutoReply(ctx, params)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) FindConnectedAccountByPlatformAccountID(ctx context.Context, platform, accountID string) (*db.SocialAccount, error) {
	row, err := r.q.FindConnectedSocialAccountByPlatformAccountID(ctx, db.FindConnectedSocialAccountByPlatformAccountIDParams{
		Platform:  platform,
		AccountID: accountID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) GetWebhookEventByExternalID(ctx context.Context, provider, externalEventID string) (*db.WebhookEvent, error) {
	row, err := r.q.GetWebhookEventByExternalID(ctx, db.GetWebhookEventByExternalIDParams{
		Provider:        provider,
		ExternalEventID: externalEventID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) CreateWebhookEvent(ctx context.Context, params db.CreateWebhookEventParams) (*db.WebhookEvent, error) {
	row, err := r.q.CreateWebhookEvent(ctx, params)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func nullableUUID(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return database.UUIDToPgtype(*id)
}
