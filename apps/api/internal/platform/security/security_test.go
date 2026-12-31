package security

import "testing"

func TestPasswordHash(t *testing.T) {
	password := "example-test-password"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	if hash == password {
		t.Fatal("password must not be stored as plaintext")
	}

	if !VerifyPassword(password, hash) {
		t.Fatal("valid password rejected")
	}

	if VerifyPassword("wrong-password", hash) {
		t.Fatal("invalid password accepted")
	}

	if VerifyPassword(password, "invalid-hash") {
		t.Fatal("malformed hash accepted")
	}

	secondHash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	if hash == secondHash {
		t.Fatal("password hashes should use unique salts")
	}
}

func TestSessionToken(t *testing.T) {
	token, hash, err := GenerateSessionToken()
	if err != nil {
		t.Fatal(err)
	}

	if token == "" {
		t.Fatal("session token is empty")
	}

	if len(hash) != 64 {
		t.Fatal("invalid session hash length")
	}

	if HashSessionToken(token) != hash {
		t.Fatal("session hash mismatch")
	}

	secondToken, _, err := GenerateSessionToken()
	if err != nil {
		t.Fatal(err)
	}

	if token == secondToken {
		t.Fatal("session tokens should be unique")
	}
}
