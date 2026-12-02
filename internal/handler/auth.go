package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/muhammadasad70/goauth/internal/middleware"
	"github.com/muhammadasad70/goauth/internal/service"
)

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterResponse struct {
	UserID  int64  `json:"user_id"`
	Message string `json:"message"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthService interface {
	RegisterUser(
		ctx context.Context,
		email string,
		password string,
	) (int64, error)

	LoginUser(
		ctx context.Context,
		email string,
		password string,
	) (service.LoginResult, error)
	LogoutUser(
		ctx context.Context,
		sessionID string,
	) error
}
type AuthHandler struct {
	service AuthService
}

func NewAuthHandler(service AuthService) *AuthHandler {
	return &AuthHandler{
		service: service,
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid Body", http.StatusBadRequest)
		return
	}

	userID, err := h.service.RegisterUser(
		r.Context(),
		req.Email,
		req.Password,
	)
	if err != nil {
		if errors.Is(err, service.ErrInvalidEmail) ||
			errors.Is(err, service.ErrInvalidPassword) ||
			errors.Is(err, service.ErrPasswordTooLong) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		log.Println("Registration failed: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	response := RegisterResponse{
		UserID:  userID,
		Message: "User register successfully",
	}
	w.Header().Set("Content-Type", "Application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid json: %w", http.StatusBadRequest)
		return

	}
	result, err := h.service.LoginUser(
		r.Context(),
		req.Email,
		req.Password,
	)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			http.Error(w, "Invalid email and password", http.StatusUnauthorized)
			return
		}
		log.Println("login failed: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return

	}
	response := map[string]interface{}{
		"user_id":      result.UserID,
		"access_token": result.AccesseToken,
		"token_type":   "Bearer",
		"expire_in":    900,
	}
	w.Header().Set("Content-Type", "Application/json")
	json.NewEncoder(w).Encode(response)
}
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	sessionID, ok := middleware.GetSessionID(r.Context())
	if !ok || sessionID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return

	}
	if err := h.service.LogoutUser(r.Context(), sessionID); err != nil {
		http.Error(w, "logout failed", http.StatusInternalServerError)
		return

	}
	w.WriteHeader(http.StatusNoContent)

}
