package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kaesc/cafe-platform/apps/api/internal/platform/security"
)

var ErrInvalidCredentials = errors.New(
	"invalid email or password",
)

const sessionTTL = 8 * time.Hour

type Service struct {
	repo      Repository
	dummyHash string
}

func NewService(repo Repository) (*Service, error) {
	dummyHash, err := security.HashPassword(
		"unused-dummy-password-for-verification",
	)

	if err != nil {
		return nil, err
	}

	return &Service{
		repo:      repo,
		dummyHash: dummyHash,
	}, nil
}

func (s *Service) Login(
	ctx context.Context,
	input LoginInput,
) (LoginResult, error) {
	email := strings.ToLower(
		strings.TrimSpace(input.Email),
	)

	if email == "" ||
		len(email) > 254 ||
		input.Password == "" ||
		len(input.Password) > 1024 {
		return LoginResult{}, ErrInvalidCredentials
	}

	account, err := s.repo.FindByEmail(ctx, email)

	if errors.Is(err, ErrAccountNotFound) {
		security.VerifyPassword(
			input.Password,
			s.dummyHash,
		)

		return LoginResult{}, ErrInvalidCredentials
	}

	if err != nil {
		return LoginResult{}, fmt.Errorf(
			"find staff account: %w",
			err,
		)
	}

	if !security.VerifyPassword(
		input.Password,
		account.PasswordHash,
	) {
		return LoginResult{}, ErrInvalidCredentials
	}

	memberships, err := s.repo.ListMemberships(
		ctx,
		account.ID,
	)

	if err != nil {
		return LoginResult{}, fmt.Errorf(
			"list staff memberships: %w",
			err,
		)
	}

	if len(memberships) == 0 {
		return LoginResult{}, ErrInvalidCredentials
	}

	token, tokenHash, err := security.GenerateSessionToken()

	if err != nil {
		return LoginResult{}, fmt.Errorf(
			"generate session token: %w",
			err,
		)
	}

	expiresAt := time.Now().UTC().Add(sessionTTL)

	err = s.repo.CreateSession(
		ctx,
		account.ID,
		tokenHash,
		expiresAt,
	)

	if err != nil {
		return LoginResult{}, fmt.Errorf(
			"create staff session: %w",
			err,
		)
	}

	return LoginResult{
		Profile: StaffProfile{
			ID:          account.ID,
			Email:       account.Email,
			DisplayName: account.DisplayName,
			Memberships: memberships,
		},
		Token:     token,
		ExpiresAt: expiresAt,
	}, nil
}
