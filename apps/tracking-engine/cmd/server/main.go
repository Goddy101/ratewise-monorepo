package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"ratewise/tracking-engine/internal/api"
)

func main() {
	// 1. Initialize PostgreSQL Connection Pool
	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		dbUrl = "postgres://postgres:password@localhost:5432/ratewise?sslmode=disable"
	}

	config, err := pgxpool.ParseConfig(dbUrl)
	if err != nil {
		log.Fatalf("FATAL: Unable to parse DB config: %v\n", err)
	}
	
	// Make connections configurable, fallback to 50
	maxConns := 50
	if envMax := os.Getenv("DB_MAX_CONNS"); envMax != "" {
		if parsed, err := strconv.Atoi(envMax); err == nil {
			maxConns = parsed
		}
	}
	config.MaxConns = int32(maxConns)

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		log.Fatalf("FATAL: Unable to connect to database: %v\n", err)
	}
	defer pool.Close()

	// 2. Initialize the Async Click Writer with a WaitGroup
	clickQueue := make(chan api.ClickPayload, 10000)
	var wg sync.WaitGroup
	
	// Start the background worker
	wg.Add(1)
	go func() {
		defer wg.Done()
		api.ClickDBWorker(pool, clickQueue)
	}()

	// 3. Initialize Fiber App with strict production timeouts
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		Prefork:               os.Getenv("GO_ENV") == "production", 
		ReadTimeout:           5 * time.Second,
		WriteTimeout:          10 * time.Second,
		IdleTimeout:           15 * time.Second,
	})

	// Health check endpoint for Azure/Docker load balancers
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	// 4. Mount Routes
	api.SetupRoutes(app, clickQueue)

	// 5. Graceful Shutdown Listener
	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		log.Printf("RateWise Tracking Engine running on :%s", port)
		if err := app.Listen(":" + port); err != nil {
			log.Fatalf("FATAL: Fiber server failed: %v", err)
		}
	}()

	// Intercept OS termination signals (CTRL+C, Docker stop, Azure scale down)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server gracefully...")

	// Stop accepting new HTTP requests
	if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}

	// Close the channel so the worker knows no more clicks are coming
	close(clickQueue)
	
	// Wait for the worker to finish flushing remaining clicks to Postgres
	log.Println("Draining click queue to PostgreSQL...")
	wg.Wait()
	log.Println("All revenue tracked. Server stopped safely.")
}