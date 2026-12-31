package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/kaesc/cafe-platform/apps/api/internal/config"
	"github.com/kaesc/cafe-platform/apps/api/internal/platform/database"
	cache "github.com/kaesc/cafe-platform/apps/api/internal/platform/redis"
	generated "github.com/kaesc/cafe-platform/apps/api/db/generated"
	auth "github.com/kaesc/cafe-platform/apps/api/internal/modules/auth"
)
	
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// PostgreSQL
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("postgres connection failed: %w", err)
	}
	defer db.Close()

	log.Println("PostgreSQL connected successfully")

	// Redis
	rdb, err := cache.Connect(cfg.RedisURL)
	if err != nil {
		return fmt.Errorf("redis configuration failed: %w", err)
	}
	defer rdb.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Println("Redis unavailable; running in degraded mode")
	} else {
		log.Println("Redis connected successfully")
	}

	cancel()

	// Fiber
	app := fiber.New()

	// Authentication module
	queries := generated.New(db)

	authRepository := auth.NewRepository(queries)

	authService, err := auth.NewService(authRepository)
	if err != nil {
		return fmt.Errorf(
			"initialize auth service: %w",
			err,
		)
	}

	authHandler := auth.NewHandler(
		authService,
		cfg.AppEnv != "development",
	)

	apiV1 := app.Group("/api/v1")

	auth.RegisterRoutes(apiV1, authHandler)

	app.Get("/api/v1/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "Cafe API is running",
		})
	})

	app.Get("/health/live", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "alive",
		})
	})

	app.Get("/health/ready", func(c fiber.Ctx) error {
		dbCtx, cancelDB := context.WithTimeout(
			context.Background(),
			2*time.Second,
		)
		defer cancelDB()

		if err := db.Ping(dbCtx); err != nil {
			return c.Status(503).JSON(fiber.Map{
				"status":   "unavailable",
				"postgres": "disconnected",
			})
		}

		redisCtx, cancelRedis := context.WithTimeout(
			context.Background(),
			2*time.Second,
		)
		defer cancelRedis()

		redisStatus := "connected"
		status := "ready"

		if err := rdb.Ping(redisCtx).Err(); err != nil {
			redisStatus = "disconnected"
			status = "degraded"
		}

		return c.JSON(fiber.Map{
			"status":   status,
			"postgres": "connected",
			"redis":    redisStatus,
		})
	})

	return app.Listen(cfg.HTTPAddr)
}
