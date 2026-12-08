package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/muhammadasad70/goauth/internal/cache"
	"github.com/muhammadasad70/goauth/internal/config"
	"github.com/muhammadasad70/goauth/internal/database"
	"github.com/muhammadasad70/goauth/internal/handler"
	"github.com/muhammadasad70/goauth/internal/middleware"
	"github.com/muhammadasad70/goauth/internal/ratelimit"
	"github.com/muhammadasad70/goauth/internal/repository"
	"github.com/muhammadasad70/goauth/internal/service"
	"github.com/muhammadasad70/goauth/internal/session"
)

func main() {
	cfg := config.Load()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := database.Connect(ctx, databaseURL)
	if err != nil {
		log.Fatal("Database connection failed", err)
	}
	defer pool.Close()
	log.Println("Successfully connected to PostgreSQL")
	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < 32 {
		log.Fatal("JWT_SECRET must contain at least 32 bytes")

	}
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		log.Fatal("REDIS_ADDR is required")
	}
	redisClient, err := cache.NewRedisClient(
		context.Background(),
		redisAddr,
	)
	redisLimiter := ratelimit.NewRedisLimiter(redisClient)
	if err != nil {
		log.Fatalf("failed to connect redis: %v", err)
	}
	defer redisClient.Close()
	log.Println("Redis connected successfully")
	sessionStore := session.NewRedisStore(redisClient)

	userRepo := repository.NewUserRepository(pool)

	authService := service.NewAuthService(userRepo, []byte(jwtSecret), sessionStore)

	authHandler := handler.NewAuthHandler(authService)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", handler.HealthHandler)
	mux.Handle("POST /register", middleware.RateLimit(redisLimiter, "register", 3, time.Minute)(http.HandlerFunc(authHandler.Register)))
	mux.Handle(
		"POST /login", middleware.RateLimit(redisLimiter, "login", 5, time.Minute)(http.HandlerFunc(authHandler.Login)),
	)
	mux.Handle(
		"GET /profile", middleware.AuthMiddleware([]byte(jwtSecret), sessionStore)(http.HandlerFunc(handler.ProfileHandler)),
	)
	mux.Handle(
		"POST /logout", middleware.AuthMiddleware([]byte(jwtSecret), sessionStore)(http.HandlerFunc(authHandler.Logout)),
	)

	log.Println("Server running on the port", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, mux))
}
