package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/toddllm/rabbit-player-service/internal/auth"
	"github.com/toddllm/rabbit-player-service/internal/database"
	"github.com/toddllm/rabbit-player-service/internal/handlers"
	"github.com/toddllm/rabbit-player-service/internal/middleware"
)

func main() {
	// Configuration
	host := getEnv("HOST", "0.0.0.0")
	port := getEnv("PORT", "8003")
	postgresURL := getEnv("POSTGRES_URL", "postgresql://localhost:5432/rabbit_players?sslmode=disable")
	jwtSecret := getEnv("JWT_SECRET", "your-secret-key-change-in-production")
	accessTokenDuration := 15 * time.Minute
	refreshTokenDuration := 7 * 24 * time.Hour

	log.Printf("Starting RABBIT Player Service v0.1.0")
	log.Printf("Configuration:")
	log.Printf("  Host: %s", host)
	log.Printf("  Port: %s", port)
	log.Printf("  PostgreSQL: %s", postgresURL)
	log.Printf("  Access Token Duration: %s", accessTokenDuration)
	log.Printf("  Refresh Token Duration: %s", refreshTokenDuration)

	// Connect to PostgreSQL
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, postgresURL)
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}
	defer pool.Close()

	// Ping database
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Failed to ping PostgreSQL: %v", err)
	}
	log.Println("Connected to PostgreSQL")

	// Initialize schema
	if err := database.InitSchema(ctx, pool); err != nil {
		log.Fatalf("Failed to initialize schema: %v", err)
	}
	log.Println("Database schema initialized")

	// Initialize dependencies
	userRepo := database.NewUserRepository(pool)
	jwtManager := auth.NewJWTManager(jwtSecret, accessTokenDuration, refreshTokenDuration)
	handler := handlers.NewHandler(userRepo, jwtManager)

	// Create router
	router := mux.NewRouter()

	// Apply global middleware
	router.Use(middleware.CORSMiddleware)
	router.Use(middleware.LoggingMiddleware)

	// Public routes
	router.HandleFunc("/health", handler.HealthCheck).Methods("GET")
	router.HandleFunc("/auth/register", handler.Register).Methods("POST")
	router.HandleFunc("/auth/login", handler.Login).Methods("POST")
	router.HandleFunc("/users/{id}", handler.GetUserByID).Methods("GET")

	// Protected routes (require authentication)
	protected := router.PathPrefix("/").Subrouter()
	protected.Use(middleware.AuthMiddleware(jwtManager))
	protected.HandleFunc("/profile", handler.GetProfile).Methods("GET")
	protected.HandleFunc("/profile", handler.UpdateProfile).Methods("PATCH")

	// Start server
	addr := fmt.Sprintf("%s:%s", host, port)
	server := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("🚀 Player Service listening on http://%s", addr)
		log.Printf("   Health check: http://%s/health", addr)
		log.Printf("   Register: POST http://%s/auth/register", addr)
		log.Printf("   Login: POST http://%s/auth/login", addr)
		log.Printf("   Profile: GET http://%s/profile (authenticated)", addr)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
