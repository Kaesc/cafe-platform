package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kaesc/cafe-platform/apps/api/internal/platform/security"
)

type fakeRepository struct {
	account     StaffAccount
	findErr     error
	memberships []Membership
	sessionHash string
}

func (f *fakeRepository) FindByEmail(
	ctx context.Context,
	email string,
) (StaffAccount, error) {
	return f.account, f.findErr
}

func (f *fakeRepository) ListMemberships(
	ctx context.Context,
	staffID uuid.UUID,
) ([]Membership, error) {
	return f.memberships, nil
}

func (f *fakeRepository) CreateSession(
	ctx context.Context,
	staffID uuid.UUID,
	tokenHash string,
	expiresAt time.Time,
) error {
	f.sessionHash = tokenHash
	return nil
}

func TestLogin(t *testing.T) {
	password := "example-test-password"

	hash, err := security.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	repo := &fakeRepository{
		account: StaffAccount{
			ID:           uuid.New(),
			Email:        "admin@example.test",
			DisplayName:  "Cafe Admin",
			PasswordHash: hash,
		},
		memberships: []Membership{
			{
				BranchID:   uuid.New(),
				BranchName: "Cafe Depok",
				Role:       "ADMIN",
			},
		},
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("successful login", func(t *testing.T) {
		result, err := service.Login(
			context.Background(),
			LoginInput{
				Email:    repo.account.Email,
				Password: password,
			},
		)

		if err != nil {
			t.Fatal(err)
		}

		if result.Token == "" {
			t.Fatal("expected session token")
		}

		if repo.sessionHash != security.HashSessionToken(
			result.Token,
		) {
			t.Fatal("session hash mismatch")
		}
	})

	t.Run("incorrect password", func(t *testing.T) {
		repo.sessionHash = ""

		_, err := service.Login(
			context.Background(),
			LoginInput{
				Email:    repo.account.Email,
				Password: "wrong-password",
			},
		)

		if !errors.Is(err, ErrInvalidCredentials) {
			t.Fatal("expected invalid credentials error")
		}

		if repo.sessionHash != "" {
			t.Fatal("unexpected session creation")
		}
	})

	t.Run("account not found", func(t *testing.T) {
		repo.findErr = ErrAccountNotFound
		repo.sessionHash = ""

		defer func() {
			repo.findErr = nil
		}()

		_, err := service.Login(
			context.Background(),
			LoginInput{
				Email:    "unknown@example.test",
				Password: password,
			},
		)

		if !errors.Is(err, ErrInvalidCredentials) {
			t.Fatal("expected invalid credentials error")
		}

		if repo.sessionHash != "" {
			t.Fatal("unexpected session creation")
		}
	})

	t.Run("no active memberships", func(t *testing.T) {
		repo.memberships = nil
		repo.sessionHash = ""

		_, err := service.Login(
			context.Background(),
			LoginInput{
				Email:    repo.account.Email,
				Password: password,
			},
		)

		if !errors.Is(err, ErrInvalidCredentials) {
			t.Fatal("expected invalid credentials error")
		}

		if repo.sessionHash != "" {
			t.Fatal("unexpected session creation")
		}
	})
}
