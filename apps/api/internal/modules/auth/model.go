package auth

import (
	"time"

	"github.com/google/uuid"
)

type LoginInput struct {
	Email    string
	Password string
}

type StaffAccount struct {
	ID           uuid.UUID
	Email        string
	DisplayName  string
	PasswordHash string `json:"-"`
}

type Membership struct {
	BranchID   uuid.UUID `json:"branch_id"`
	BranchName string    `json:"branch_name"`
	Role       string    `json:"role"`
}

type StaffProfile struct {
	ID          uuid.UUID    `json:"id"`
	Email       string       `json:"email"`
	DisplayName string       `json:"display_name"`
	Memberships []Membership `json:"memberships"`
}

type LoginResult struct {
	Profile   StaffProfile `json:"profile"`
	Token     string       `json:"-"`
	ExpiresAt time.Time    `json:"expires_at"`
}
