package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/muhammadasad70/goauth/internal/service"
)

type fakeAuthService struct {
	loginResult service.LoginResult
	loginErr    error
}

func (f *fakeAuthService) RegisterUser(
	ctx context.Context,
	email string,
	password string,
) (int64, error) {
	return 1, nil
}

func (f *fakeAuthService) LoginUser(
	ctx context.Context,
	email string,
	password string,
) (service.LoginResult, error) {
	return f.loginResult, f.loginErr
}

func (f *fakeAuthService) LogoutUser(
	ctx context.Context,
	sessionID string,
) error {
	return nil
}

func TestLoginHandler(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		loginErr   error
		wantStatus int
	}{
		{
			name:       "successful login",
			body:       `{"email":"test@example.com","password":"TestPass123!"}`,
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid credentials",
			body:       `{"email":"test@example.com","password":"wrong"}`,
			loginErr:   service.ErrInvalidCredentials,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "invalid JSON",
			body:       `{invalid-json}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "internal service error",
			body:       `{"email":"test@example.com","password":"TestPass123!"}`,
			loginErr:   errors.New("database unavailable"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeService := &fakeAuthService{
				loginResult: service.LoginResult{
					UserID:       1,
					AccesseToken: "fake-access-token",
				},
				loginErr: tt.loginErr,
			}

			h := NewAuthHandler(fakeService)

			req := httptest.NewRequest(
				http.MethodPost,
				"/login",
				strings.NewReader(tt.body),
			)
			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()

			h.Login(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf(
					"expected HTTP %d, got %d: %s",
					tt.wantStatus,
					rec.Code,
					rec.Body.String(),
				)
			}

			if tt.wantStatus == http.StatusOK {
				if !strings.Contains(rec.Body.String(), "fake-access-token") {
					t.Error("expected access token in response")
				}
			}
		})
	}
}
