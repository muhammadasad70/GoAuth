package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/muhammadasad70/goauth/internal/model"
	"github.com/muhammadasad70/goauth/internal/token"
	"golang.org/x/crypto/bcrypt"
)

// Fake PostgreSQL repository
type fakeUserRepo struct {
	user model.User
	err  error
}

func (f *fakeUserRepo) CreateUser(
	ctx context.Context,
	email string,
	passwordHash string,
) (int64, error) {
	return 1, nil
}

func (f *fakeUserRepo) GetUserByEmail(
	ctx context.Context,
	email string,
) (model.User, error) {
	if f.err != nil {
		return model.User{}, f.err
	}
	return f.user, nil
}

// Fake Redis session store
type fakeSessionStore struct {
	createdUserID int64
	createdID     string
	createdTTL    time.Duration
	createErr     error
}

func (f *fakeSessionStore) CreateSession(
	ctx context.Context,
	userID int64,
	sessionID string,
	ttl time.Duration,
) error {
	if f.createErr != nil {
		return f.createErr
	}

	f.createdUserID = userID
	f.createdID = sessionID
	f.createdTTL = ttl
	return nil
}

func (f *fakeSessionStore) GetSession(
	ctx context.Context,
	sessionID string,
) (int64, error) {
	return f.createdUserID, nil
}

func (f *fakeSessionStore) DeleteSession(
	ctx context.Context,
	sessionID string,
) error {
	return nil
}

func TestLoginUser(t *testing.T) {
	secret := []byte(strings.Repeat("a", 32))
	password := "TestPass123!"

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.MinCost,
	)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name          string
		repoErr       error
		inputPassword string
		redisErr      error
		wantErr       error
		wantSuccess   bool
	}{
		{
			name:          "successful login",
			inputPassword: password,
			wantSuccess:   true,
		},
		{
			name:          "wrong password",
			inputPassword: "wrongpassword",
			wantErr:       ErrInvalidCredentials,
		},
		{
			name:          "user not found",
			repoErr:       pgx.ErrNoRows,
			inputPassword: password,
			wantErr:       ErrInvalidCredentials,
		},
		{
			name:          "Redis unavailable",
			inputPassword: password,
			redisErr:      errors.New("Redis unavailable"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeUserRepo{
				user: model.User{
					ID:           1,
					Email:        "test@example.com",
					PasswordHash: string(hash),
				},
				err: tt.repoErr,
			}

			sessions := &fakeSessionStore{
				createErr: tt.redisErr,
			}

			authService := NewAuthService(
				repo,
				secret,
				sessions,
			)

			result, err := authService.LoginUser(
				context.Background(),
				"test@example.com",
				tt.inputPassword,
			)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf(
						"expected error %v, got %v",
						tt.wantErr,
						err,
					)
				}
				return
			}

			if tt.redisErr != nil {
				if err == nil {
					t.Fatal("expected Redis error, got nil")
				}
				if result.AccesseToken != "" {
					t.Fatal("expected no access token when Redis fails")
				}
				return
			}

			if !tt.wantSuccess {
				t.Fatal("test case missing expected outcome")
			}

			if err != nil {
				t.Fatalf("unexpected login error: %v", err)
			}

			if result.UserID != 1 {
				t.Errorf("expected user ID 1, got %d", result.UserID)
			}

			if result.AccesseToken == "" {
				t.Fatal("expected an access token")
			}

			// Verify the generated JWT matches the Redis session.
			userID, sessionID, err := token.ValidateAccessToken(
				result.AccesseToken,
				secret,
			)
			if err != nil {
				t.Fatalf("invalid generated JWT: %v", err)
			}

			if userID != 1 {
				t.Errorf("expected JWT user ID 1, got %d", userID)
			}

			if sessionID == "" || sessionID != sessions.createdID {
				t.Error("JWT session ID does not match Redis session ID")
			}

			if sessions.createdTTL != token.AccessTokenTTL {
				t.Errorf(
					"expected session TTL %v, got %v",
					token.AccessTokenTTL,
					sessions.createdTTL,
				)
			}
		})
	}
}
