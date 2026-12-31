package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"unicode/utf8"

	"golang.org/x/term"
)

func readPassword() (string, error) {
	fd := int(os.Stdin.Fd())

	if !term.IsTerminal(fd) {
		return "", errors.New("interactive terminal required")
	}

	fmt.Print("Password: ")

	password, err := term.ReadPassword(fd)
	fmt.Println()

	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}

	defer clear(password)

	if err := validatePassword(password); err != nil {
		return "", err
	}

	fmt.Print("Confirm password: ")

	confirmation, err := term.ReadPassword(fd)
	fmt.Println()

	if err != nil {
		return "", fmt.Errorf("read confirmation: %w", err)
	}

	defer clear(confirmation)

	if !bytes.Equal(password, confirmation) {
		return "", errors.New("passwords do not match")
	}

	return string(password), nil
}

func validatePassword(password []byte) error {
	if !utf8.Valid(password) {
		return errors.New("password must be valid UTF-8")
	}

	if utf8.RuneCount(password) < 15 {
		return errors.New(
			"password must contain at least 15 characters",
		)
	}

	if len(password) > 1024 {
		return errors.New(
			"password must not exceed 1024 bytes",
		)
	}

	return nil
}
