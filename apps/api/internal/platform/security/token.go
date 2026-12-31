package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

const sessionTokenLength = 32

func GenerateSessionToken() (token, hash string, err error) {
	randomBytes := make([]byte, sessionTokenLength)

	if _, err := rand.Read(randomBytes); err != nil {
		return "", "", fmt.Errorf(
			"generate session token: %w",
			err,
		)
	}

	token = base64.RawURLEncoding.EncodeToString(randomBytes)
	hash = HashSessionToken(token)

	return token, hash, nil
}

func HashSessionToken(token string) string {
	hash := sha256.Sum256([]byte(token))

	return hex.EncodeToString(hash[:])
}
