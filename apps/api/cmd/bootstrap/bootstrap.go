package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "github.com/kaesc/cafe-platform/apps/api/db/generated"
)

func createInitialAdmin(
	ctx context.Context,
	pool *pgxpool.Pool,
	input bootstrapInput,
	passwordHash string,
) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.ReadCommitted,
	})

	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	defer func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)

		defer cancel()

		_ = tx.Rollback(cleanupCtx)
	}()

	queries := db.New(pool)
	qtx := queries.WithTx(tx)

	// Prevent concurrent bootstrap operations.
	_, err = tx.Exec(ctx, `
        LOCK TABLE staff_users
        IN SHARE ROW EXCLUSIVE MODE
    `)

	if err != nil {
		return fmt.Errorf("lock staff table: %w", err)
	}

	hasStaff, err := qtx.HasStaffUsers(ctx)
	if err != nil {
		return fmt.Errorf("check existing staff: %w", err)
	}

	if hasStaff {
		return errors.New(
			"bootstrap refused: staff accounts already exist",
		)
	}

	// Retrieve an existing active branch.
	branch, err := qtx.GetBranchBySlug(
		ctx,
		input.branchSlug,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		branchID, err := newUUID()
		if err != nil {
			return err
		}

		branch, err = qtx.CreateBranch(
			ctx,
			db.CreateBranchParams{
				ID:           branchID,
				Name:         input.branchName,
				Slug:         input.branchSlug,
				Address:      input.branchAddress,
				OpeningHours: []byte(`{}`),
			},
		)

		if err != nil {
			return fmt.Errorf("create branch: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("get branch: %w", err)
	} else if branch.Name != input.branchName {
		return errors.New(
			"an existing branch has the same slug but a different name",
		)
	}

	// Create the administrator.
	staffID, err := newUUID()
	if err != nil {
		return err
	}

	staff, err := qtx.CreateStaffUser(
		ctx,
		db.CreateStaffUserParams{
			ID:           staffID,
			Email:        input.adminEmail,
			DisplayName:  input.adminName,
			PasswordHash: passwordHash,
		},
	)

	if err != nil {
		return fmt.Errorf("create staff user: %w", err)
	}

	// Assign the administrator to the branch.
	membershipID, err := newUUID()
	if err != nil {
		return err
	}

	_, err = qtx.CreateStaffMembership(
		ctx,
		db.CreateStaffMembershipParams{
			ID:          membershipID,
			BranchID:    branch.ID,
			StaffUserID: staff.ID,
			Role:        "ADMIN",
		},
	)

	if err != nil {
		return fmt.Errorf("create staff membership: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit bootstrap: %w", err)
	}

	return nil
}

func newUUID() (pgtype.UUID, error) {
	id, err := uuid.NewRandom()

	if err != nil {
		return pgtype.UUID{}, fmt.Errorf(
			"generate UUID: %w",
			err,
		)
	}

	return pgtype.UUID{
		Bytes: id,
		Valid: true,
	}, nil
}
