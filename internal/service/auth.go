package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/muhammadasad70/goauth/internal/model"
	"github.com/muhammadasad70/goauth/internal/session"
	"github.com/muhammadasad70/goauth/internal/token"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidEmail       = errors.New("invalid email")
	ErrInvalidPassword    = errors.New("password must contain at least 8 characters")
	ErrPasswordTooLong    = errors.New("password exceeds bcrypt limit")
	ErrInvalidCredentials = errors.New("invalid email and password")
)

type LoginResult struct {
	UserID       int64
	AccesseToken string
}

type UserRepository interface {
	CreateUser(
		ctx context.Context,
		email string,
		passwordHash string,
	) (int64, error)

	GetUserByEmail(
		ctx context.Context,
		email string,
	) (model.User, error)
}

type SessionStore interface {
	CreateSession(
		ctx context.Context,
		userID int64,
		sessionID string,
		ttl time.Duration,
	) error

	GetSession(
		ctx context.Context,
		sessionID string,
	) (int64, error)

	DeleteSession(
		ctx context.Context,
		sessionID string,
	) error
}

type AuthService struct {
	repo      UserRepository
	jwtSecret []byte
	session   SessionStore
}

func NewAuthService(
	repo UserRepository,
	jwtSecret []byte,
	sessionStore SessionStore,
) *AuthService {
	return &AuthService{
		repo:      repo,
		jwtSecret: jwtSecret,
		session:   sessionStore,
	}
}

// RegisterUser validates credentials and creates a user.
func (s *AuthService) RegisterUser(
	ctx context.Context,
	email string,
	password string,
) (int64, error) {

	email = strings.TrimSpace(email)

	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return 0, ErrInvalidEmail
	}

	if len(password) < 8 {
		return 0, ErrInvalidPassword
	}

	if len([]byte(password)) > 72 {
		return 0, ErrPasswordTooLong
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return 0, fmt.Errorf("hash password: %w", err)
	}

	userID, err := s.repo.CreateUser(
		ctx,
		email,
		string(hashedPassword),
	)
	if err != nil {
		return 0, fmt.Errorf("register user: %w", err)
	}

	return userID, nil
}

// LoginUser authenticates a user and creates a Redis session.
func (s *AuthService) LoginUser(
	ctx context.Context,
	email string,
	password string,
) (LoginResult, error) {

	email = strings.TrimSpace(email)

	// Step 1: Retrieve user from PostgreSQL.
	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return LoginResult{}, ErrInvalidCredentials
		}

		return LoginResult{}, fmt.Errorf("login user: %w", err)
	}

	// Step 2: Verify password.
	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return LoginResult{}, ErrInvalidCredentials
		}

		return LoginResult{}, fmt.Errorf("verify user: %w", err)
	}

	// Step 3: Generate a secure session ID.
	sessionID, err := session.GenerateSessionID()
	if err != nil {
		return LoginResult{}, fmt.Errorf("generate session ID: %w", err)
	}

	// Step 4: Store the session in Redis with a TTL.
	err = s.session.CreateSession(
		ctx,
		user.ID,
		sessionID,
		token.AccessTokenTTL,
	)
	if err != nil {
		return LoginResult{}, fmt.Errorf("create login session: %w", err)
	}

	// Step 5: Generate a JWT containing the session ID.
	accessToken, err := token.GenerateAccessToken(
		user.ID,
		s.jwtSecret,
		sessionID,
	)
	if err != nil {
		// Clean up the Redis session if JWT generation fails.
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			3*time.Second,
		)
		defer cancel()

		cleanupErr := s.session.DeleteSession(
			cleanupCtx,
			sessionID,
		)
		if cleanupErr != nil {
			return LoginResult{}, errors.Join(
				fmt.Errorf("generate access token: %w", err),
				fmt.Errorf("cleanup login session: %w", cleanupErr),
			)
		}

		return LoginResult{}, fmt.Errorf(
			"generate access token: %w",
			err,
		)
	}

	// Step 6: Return the authenticated user and access token.
	return LoginResult{
		UserID:       user.ID,
		AccesseToken: accessToken,
	}, nil
}
func (s *AuthService) LogoutUser(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return errors.New("sessionID is required")
	}
	if err := s.session.DeleteSession(ctx, sessionID); err != nil {
		return fmt.Errorf("logout user: %w", err)
	}
	return nil
}
