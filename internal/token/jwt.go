package token

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const AccessTokenTTL = 15 * time.Minute

// GenerateAccessToken creates a signed JWT containing
// the user ID and Redis session ID.
func GenerateAccessToken(
	userID int64,
	secret []byte,
	sessionID string,
) (string, error) {

	if len(secret) < 32 {
		return "", errors.New("JWT secret must be at least 32 bytes")
	}

	if userID <= 0 {
		return "", errors.New("invalid user ID")
	}

	if sessionID == "" {
		return "", errors.New("session ID is required")
	}

	now := time.Now()

	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		ID:        sessionID,
		Issuer:    "goauth",
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(AccessTokenTTL)),
	}

	signedToken := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	tokenString, err := signedToken.SignedString(secret)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}

	return tokenString, nil
}

// ValidateAccessToken verifies the JWT and returns
// both the user ID and session ID.
func ValidateAccessToken(
	tokenString string,
	secret []byte,
) (int64, string, error) {

	if len(secret) < 32 {
		return 0, "", errors.New("JWT secret must be at least 32 bytes")
	}

	claims := &jwt.RegisteredClaims{}

	parsedToken, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(t *jwt.Token) (interface{}, error) {
			return secret, nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuer("goauth"),
	)

	if err != nil {
		return 0, "", fmt.Errorf("validate access token: %w", err)
	}

	if !parsedToken.Valid {
		return 0, "", errors.New("invalid access token")
	}

	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 {
		return 0, "", errors.New("invalid user ID")
	}

	if claims.ID == "" {
		return 0, "", errors.New("missing session ID")
	}

	return userID, claims.ID, nil
}
