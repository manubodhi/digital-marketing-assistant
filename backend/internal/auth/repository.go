package auth

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
)

type SQLRepository struct {
	queries *db.Queries
}

func NewRepository(queries *db.Queries) *SQLRepository {
	return &SQLRepository{queries: queries}
}

func (r *SQLRepository) CreateUser(ctx context.Context, id uuid.UUID, email, passwordHash, fullName string) (*db.User, error) {
	params := db.CreateUserParams{
		ID:              database.UUIDToPgtype(id),
		Email:           email,
		PasswordHash:    database.TextToPgtype(passwordHash),
		FullName:        fullName,
		IsEmailVerified: false,
	}

	u, err := r.queries.CreateUser(ctx, params)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrUserAlreadyExists
		}
		return nil, err
	}
	return &u, nil
}

func (r *SQLRepository) GetUserByEmail(ctx context.Context, email string) (*db.User, error) {
	u, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *SQLRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*db.User, error) {
	u, err := r.queries.GetUserByID(ctx, database.UUIDToPgtype(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}
