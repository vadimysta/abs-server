// @title Ad Server API
// @version 1.0
// @description High-performance Ad Redirect Microservice.
// @contact.name Poltava1717
// @BasePath /

// @securityDefinitions.apikey AdminKey
// @in header
// @name X-Admin-Key
package main

import (
	"adserver/internal/config"
	"adserver/internal/domain"
	"adserver/internal/geo"
	"adserver/internal/http/controller"
	"adserver/internal/infrastructure/repository"
	"adserver/internal/ua"
	"adserver/internal/usecase"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "adserver/docs"

	fiberadaptor "github.com/gofiber/adaptor/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}

	var handler slog.Handler
	if cfg.LogFormat == "json" {
		handler = slog.NewJSONHandler(os.Stdout, nil)
	} else {
		handler = slog.NewTextHandler(os.Stdout, nil)
	}
	slog.SetDefault(slog.New(handler))

	db, _ := connectDB(cfg.DatabaseURL)
	runMigrations(cfg.DatabaseURL)

	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisURL})
	repo := repository.NewPostgresCampaignRepository(db)
	clickStore := repository.NewRedisClickStore(rdb)

	if len(repo.GetAll()) == 0 {
		seedCampaigns(repo, cfg.CampaignsJSONPath)
	}

	ctx, stopSync := context.WithCancel(context.Background())
	syncWorker := usecase.NewClickSyncWorker(clickStore, repo, 30*time.Second)
	go syncWorker.Start(ctx)

	geoService, _ := geo.NewMaxMindGeoIP(cfg.GeoIPDBPath)
	uaParser, _ := ua.NewUAParser()

	businessMetrics := usecase.NewBusinessMetrics()
	targetingService := usecase.NewTargetingService()
	auctionService := usecase.NewAuctionService()
	adService := usecase.NewAdService(repo, clickStore, targetingService, auctionService, geoService, uaParser, businessMetrics)

	ctrl := controller.NewRedirectController(adService)

	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		ReadTimeout:           10 * time.Second,
	})

	// ✅ MIDDLEWARE USING EXISTING METRICS FROM USECASE
	app.Use(func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		duration := time.Since(start).Seconds()
		status := fmt.Sprintf("%d", c.Response().StatusCode())
		path := c.Path()

		usecase.HttpRequestsTotal.WithLabelValues(status, path).Inc()
		usecase.HttpRequestDuration.WithLabelValues(path).Observe(duration)
		return err
	})

	app.Get("/metrics", fiberadaptor.HTTPHandler(promhttp.Handler()))
	app.Get("/swagger/*", swagger.HandlerDefault) // Swagger UI
	app.Get("/", ctrl.Index)
	app.Get("/stats", ctrl.Stats)
	app.Get("/r", ctrl.Redirect)

	// Admin API Protected by Key Middleware
	admin := app.Group("/campaigns", func(c *fiber.Ctx) error {
		key := c.Get("X-Admin-Key")
		if key != cfg.AdminAPIKey {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
		}
		return c.Next()
	})
	admin.Post("/", ctrl.CreateCampaign)
	admin.Delete("/:id", ctrl.DeleteCampaign)

	// Graceful shutdown channel
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		slog.Info("Ad Server listening", "port", cfg.ServerPort)
		if err := app.Listen(":" + cfg.ServerPort); err != nil {
			slog.Error("Fiber server error", "error", err)
		}
	}()

	// Wait for termination signal
	<-sigChan
	slog.Info("Shutting down Ad Server gracefully...")

	// 1. Shutdown Fiber app (stop accepting new requests)
	if err := app.Shutdown(); err != nil {
		slog.Error("Fiber shutdown error", "error", err)
	}

	// 2. Stop ClickSyncWorker and perform final flush
	stopSync()
	time.Sleep(2 * time.Second) // Give worker some time for final flush

	// 3. Close infrastructure connections
	if db != nil {
		db.Close()
	}
	if rdb != nil {
		rdb.Close()
	}
	if geoService != nil {
		geoService.Close()
	}

	slog.Info("Ad Server stopped successfully")
}

func connectDB(url string) (*sqlx.DB, error) {
	return sqlx.Connect("postgres", url)
}

func runMigrations(url string) {
	m, err := migrate.New("file://migrations", url)
	if err != nil {
		slog.Warn("Failed to create migration instance", "error", err)
		return
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		slog.Warn("Migrations failed", "error", err)
	}
}

func seedCampaigns(repo domain.CampaignRepository, filename string) {
	data, err := os.ReadFile(filename)
	if err != nil {
		slog.Warn("Failed to read campaigns file", "error", err)
		return
	}
	var campaigns []*domain.Campaign
	if err := json.Unmarshal(data, &campaigns); err != nil {
		slog.Warn("Failed to unmarshal campaigns", "error", err)
		return
	}
	for _, c := range campaigns {
		repo.Add(c)
	}
}
