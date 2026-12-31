package security

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	memory      uint32 = 19 * 1024
	iterations  uint32 = 2
	parallelism uint8  = 1
	saltLength         = 16
	keyLength   uint32 = 32

	maxPasswordLength = 1024
)

func HashPassword(password string) (string, error) {
	if len(password) == 0 || len(password) > maxPasswordLength {
		return "", errors.New("invalid password length")
	}

	salt := make([]byte, saltLength)

	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		iterations,
		memory,
		parallelism,
		keyLength,
	)

	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
	encodedHash := base64.RawStdEncoding.EncodeToString(hash)

	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		memory,
		iterations,
		parallelism,
		encodedSalt,
		encodedHash,
	), nil
}

func VerifyPassword(password, encodedHash string) bool {
	if len(password) == 0 || len(password) > maxPasswordLength {
		return false
	}

	parts := strings.Split(encodedHash, "$")

	if len(parts) != 6 ||
		parts[0] != "" ||
		parts[1] != "argon2id" ||
		parts[2] != fmt.Sprintf("v=%d", argon2.Version) ||
		parts[3] != fmt.Sprintf(
			"m=%d,t=%d,p=%d",
			memory,
			iterations,
			parallelism,
		) {
		return false
	}

	encoding := base64.RawStdEncoding.Strict()

	if len(parts[4]) != encoding.EncodedLen(saltLength) ||
		len(parts[5]) != encoding.EncodedLen(int(keyLength)) {
		return false
	}

	salt, err := encoding.DecodeString(parts[4])
	if err != nil || len(salt) != saltLength {
		return false
	}

	expectedHash, err := encoding.DecodeString(parts[5])
	if err != nil || len(expectedHash) != int(keyLength) {
		return false
	}

	actualHash := argon2.IDKey(
		[]byte(password),
		salt,
		iterations,
		memory,
		parallelism,
		keyLength,
	)

	return subtle.ConstantTimeCompare(
		actualHash,
		expectedHash,
	) == 1
}
