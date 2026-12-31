package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/kaesc/cafe-platform/apps/api/internal/config"
	"github.com/kaesc/cafe-platform/apps/api/internal/platform/database"
	"github.com/kaesc/cafe-platform/apps/api/internal/platform/security"
)

type bootstrapInput struct {
	branchName    string
	branchSlug    string
	branchAddress string
	adminName     string
	adminEmail    string
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	branchName := flag.String(
		"branch-name", "", "Name of the first branch",
	)

	branchSlug := flag.String(
		"branch-slug", "", "Unique branch slug",
	)

	branchAddress := flag.String(
		"branch-address", "", "Branch address",
	)

	adminName := flag.String(
		"admin-name", "", "Administrator display name",
	)

	adminEmail := flag.String(
		"admin-email", "", "Administrator email",
	)

	flag.Parse()

	input := bootstrapInput{
		branchName: strings.TrimSpace(*branchName),
		branchSlug: strings.ToLower(
			strings.TrimSpace(*branchSlug),
		),
		branchAddress: strings.TrimSpace(*branchAddress),
		adminName:     strings.TrimSpace(*adminName),
		adminEmail: strings.ToLower(
			strings.TrimSpace(*adminEmail),
		),
	}

	if err := validateInput(input); err != nil {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	password, err := readPassword()
	if err != nil {
		return err
	}

	passwordHash, err := security.HashPassword(password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	pool, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect to PostgreSQL: %w", err)
	}

	defer pool.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)

	defer cancel()

	if err := createInitialAdmin(
		ctx,
		pool,
		input,
		passwordHash,
	); err != nil {
		return err
	}

	fmt.Println("Bootstrap completed successfully")
	fmt.Println("Branch:", input.branchSlug)
	fmt.Println("Address:", input.branchAddress)
	fmt.Println("Administrator:", input.adminEmail)
	fmt.Println("Role: ADMIN")

	return nil
}

func validateInput(input bootstrapInput) error {
	if input.branchName == "" {
		return errors.New("branch name is required")
	}

	if input.branchSlug == "" {
		return errors.New("branch slug is required")
	}

	if input.branchAddress == "" {
		return errors.New("branch address is required")
	}

	if input.adminName == "" {
		return errors.New("administrator name is required")
	}

	slugPattern := regexp.MustCompile(
		`^[a-z0-9]+(-[a-z0-9]+)*$`,
	)

	if !slugPattern.MatchString(input.branchSlug) {
		return errors.New("invalid branch slug")
	}

	address, err := mail.ParseAddress(input.adminEmail)

	if err != nil || address.Address != input.adminEmail {
		return errors.New("invalid administrator email")
	}

	return nil
}
