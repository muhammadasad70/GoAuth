package token

import (
	"strings"
	"testing"
)

func TestGenerateAccesstoken(t *testing.T) {
	secret := []byte(strings.Repeat("a", 32))
	userID := int64(1)
	sessionID := "test-session-123"

	accessToken, err := GenerateAccessToken(
		userID,
		secret,
		sessionID,
	)

	if err != nil {
		t.Fatalf("expected no error,got:%v", err)
	}
	if accessToken == "" {
		t.Fatalf("expected a non empty access token")

	}
	gotUserID, gotSessionID, err := ValidateAccessToken(

		accessToken,
		secret,
	)
	if err != nil {
		t.Fatalf("expected valid token but got: %v", err)
	}

	if gotUserID != userID {
		t.Errorf("expected user ID %d, got %d", userID, gotUserID)
	}

	if gotSessionID != sessionID {
		t.Errorf("expected session ID %s, got %s", sessionID, gotSessionID)
	}
}

func TestGenerateAccessTokenTable(t *testing.T) {
	validSecret := []byte(strings.Repeat("a", 32))

	tests := []struct {
		name      string
		userID    int64
		secret    []byte
		sessionID string
		wantErr   bool
	}{
		{
			name:      "valid-input",
			userID:    1,
			secret:    validSecret,
			sessionID: "session-123",
			wantErr:   false,
		},
		{
			name:      "zero user ID",
			userID:    0,
			secret:    validSecret,
			sessionID: "session-123",
			wantErr:   true,
		},
		{
			name:      "negative user ID",
			userID:    -1,
			secret:    validSecret,
			sessionID: "session-123",
			wantErr:   true,
		},
		{
			name:      "empty session ID",
			userID:    1,
			secret:    validSecret,
			sessionID: "",
			wantErr:   true,
		},
		{
			name:      "short JWT secret",
			userID:    1,
			secret:    []byte("short-secret"),
			sessionID: "session-123",
			wantErr:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accessToken, err := GenerateAccessToken(
				tt.userID,
				tt.secret,
				tt.sessionID,
			)
			if (err != nil) != tt.wantErr {
				t.Fatalf(
					"GenerateAccessToken() error = %v, wantErr = %v",
					err,
					tt.wantErr,
				)
			}
			if !tt.wantErr && accessToken == "" {
				t.Error("expected a non-empty access token")
			}
			if tt.wantErr && accessToken != "" {
				t.Error("expected an empty token when generation fails")
			}
		})
	}
}
