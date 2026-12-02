package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/muhammadasad70/goauth/internal/session"
	"github.com/muhammadasad70/goauth/internal/token"
)

type SessionReader interface {
	GetSession(ctx context.Context, sessionID string) (int64, error)
}

type contextKey string

const (
	userIDKey    contextKey = "userID"
	sessionIDKey contextKey = "sessionID"
)

func AuthMiddleware(secret []byte, sessions SessionReader) func(http.Handler) http.Handler {

	return func(next http.Handler) http.Handler {

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			authHeader := r.Header.Get("Authorization")

			parts := strings.Fields(authHeader)

			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			userID, sessionID, err := token.ValidateAccessToken(parts[1], secret)

			if err != nil {
				http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
				return
			}
			sessionUserID, err := sessions.GetSession(
				r.Context(),
				sessionID,
			)
			if errors.Is(err, session.ErrSessionNotFound) {
				http.Error(w, "session expired orrevoked", http.StatusUnauthorized)
				return
			}
			if err != nil {
				http.Error(w, "authentication temporarily unavailable", http.StatusServiceUnavailable)
				return
			}
			if sessionUserID != userID {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, userID)
			ctx = context.WithValue(ctx, sessionIDKey, sessionID)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
func GetUserID(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(userIDKey).(int64)
	return userID, ok
}
func GetSessionID(ctx context.Context) (string, bool) {
	sessionID, ok := ctx.Value(sessionIDKey).(string)
	return sessionID, ok

}
