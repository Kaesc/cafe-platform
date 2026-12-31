package auth

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/kaesc/cafe-platform/apps/api/db/generated"
)

var ErrAccountNotFound = errors.New(
	"staff account not found",
)

type Repository interface {
	FindByEmail(
		ctx context.Context,
		email string,
	) (StaffAccount, error)

	ListMemberships(
		ctx context.Context,
		staffID uuid.UUID,
	) ([]Membership, error)

	CreateSession(
		ctx context.Context,
		staffID uuid.UUID,
		tokenHash string,
		expiresAt time.Time,
	) error
}

type PostgresRepository struct {
	queries *db.Queries
}

func NewRepository(
	queries *db.Queries,
) *PostgresRepository {
	return &PostgresRepository{
		queries: queries,
	}
}

func (r *PostgresRepository) FindByEmail(
	ctx context.Context,
	email string,
) (StaffAccount, error) {
	user, err := r.queries.GetStaffByEmail(
		ctx,
		email,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return StaffAccount{}, ErrAccountNotFound
	}

	if err != nil {
		return StaffAccount{}, err
	}

	return StaffAccount{
		ID:           uuid.UUID(user.ID.Bytes),
		Email:        user.Email,
		DisplayName:  user.DisplayName,
		PasswordHash: user.PasswordHash,
	}, nil
}

func (r *PostgresRepository) ListMemberships(
	ctx context.Context,
	staffID uuid.UUID,
) ([]Membership, error) {
	rows, err := r.queries.ListActiveStaffMemberships(
		ctx,
		toPGUUID(staffID),
	)

	if err != nil {
		return nil, err
	}

	memberships := make([]Membership, 0, len(rows))

	for _, row := range rows {
		memberships = append(
			memberships,
			Membership{
				BranchID:   uuid.UUID(row.BranchID.Bytes),
				BranchName: row.BranchName,
				Role:       row.Role,
			},
		)
	}

	return memberships, nil
}

func (r *PostgresRepository) CreateSession(
	ctx context.Context,
	staffID uuid.UUID,
	tokenHash string,
	expiresAt time.Time,
) error {
	sessionID, err := uuid.NewRandom()

	if err != nil {
		return err
	}

	_, err = r.queries.CreateStaffSession(
		ctx,
		db.CreateStaffSessionParams{
			ID:          toPGUUID(sessionID),
			StaffUserID: toPGUUID(staffID),
			TokenHash:   tokenHash,
			ExpiresAt: pgtype.Timestamptz{
				Time:  expiresAt,
				Valid: true,
			},
		},
	)

	return err
}

func toPGUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{
		Bytes: id,
		Valid: true,
	}
}
