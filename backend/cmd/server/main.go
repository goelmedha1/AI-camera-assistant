package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"github.com/medhagoel/ai-camera-assistant/backend/internal/handler"
	"github.com/medhagoel/ai-camera-assistant/backend/internal/repository"
	"github.com/medhagoel/ai-camera-assistant/backend/internal/service"
)

func main() {
	// Load .env file (ignore error if file doesn't exist)
	godotenv.Load()

	// Database connection
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("Unable to ping database: %v", err)
	}
	log.Println("Connected to database")

	// Repositories
	cameraRepo := repository.NewCameraRepo(pool)
	historyRepo := repository.NewHistoryRepo(pool)

	// Services
	client := anthropic.NewClient()
	svc := service.NewCameraService(client, cameraRepo, historyRepo)

	// Handlers
	recommendH := handler.NewRecommendHandler(svc)
	cameraH := handler.NewCameraHandler(cameraRepo)
	historyH := handler.NewHistoryHandler(historyRepo)

	// Router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://localhost:3001"},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Post("/api/recommend", recommendH.HandleRecommend)
	r.Get("/api/cameras", cameraH.HandleGetCameras)
	r.Get("/api/history", historyH.HandleGetHistory)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on :%s", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%s", port), r); err != nil {
		log.Fatal(err)
	}
}
