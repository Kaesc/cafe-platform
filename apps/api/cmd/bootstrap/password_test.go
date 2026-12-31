package main

import (
	"strings"
	"testing"
)

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "valid password",
			input:   "example-strong-password",
			wantErr: false,
		},
		{
			name:    "empty password",
			input:   "",
			wantErr: true,
		},
		{
			name:    "short password",
			input:   "short",
			wantErr: true,
		},
		{
			name:    "password too long",
			input:   strings.Repeat("a", 1025),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePassword([]byte(tt.input))

			if (err != nil) != tt.wantErr {
				t.Errorf(
					"unexpected error state: %v",
					err,
				)
			}
		})
	}
}
