package brandkit

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
)

type SQLRepository struct {
	queries *db.Queries
}

func NewRepository(queries *db.Queries) *SQLRepository {
	return &SQLRepository{queries: queries}
}

func (r *SQLRepository) GetByWorkspaceID(ctx context.Context, workspaceID uuid.UUID) (*db.BrandKit, error) {
	row, err := r.queries.GetBrandKitByWorkspaceID(ctx, database.UUIDToPgtype(workspaceID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

func (r *SQLRepository) Upsert(
	ctx context.Context,
	id, workspaceID uuid.UUID,
	brandName, industry string,
	colorsJSON []byte,
	logoURL *string,
	brandVoice string,
	fontsJSON []byte,
) (*db.BrandKit, error) {
	logoPg := database.TextToPgtype("")
	if logoURL != nil {
		logoPg = database.TextToPgtype(*logoURL)
	}

	row, err := r.queries.UpsertBrandKit(ctx, db.UpsertBrandKitParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
		BrandName:   brandName,
		Industry:    industry,
		Colors:      colorsJSON,
		LogoUrl:     logoPg,
		BrandVoice:  brandVoice,
		Fonts:       fontsJSON,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *SQLRepository) UpdateLogo(ctx context.Context, workspaceID uuid.UUID, logoURL string) error {
	return r.queries.UpdateBrandKitLogo(ctx, db.UpdateBrandKitLogoParams{
		WorkspaceID: database.UUIDToPgtype(workspaceID),
		LogoUrl:     database.TextToPgtype(logoURL),
	})
}
