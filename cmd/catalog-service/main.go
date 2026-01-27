package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	httphandler "github.com/stevenbode/softserve/internal/catalog/adapters/http"
	"github.com/stevenbode/softserve/internal/catalog/adapters/outbox"
	postgresadapter "github.com/stevenbode/softserve/internal/catalog/adapters/postgres"
	"github.com/stevenbode/softserve/internal/catalog/app"
	"github.com/stevenbode/softserve/internal/platform/messaging"
	"github.com/stevenbode/softserve/internal/platform/observability"
	"github.com/stevenbode/softserve/internal/platform/security"
)

func main() {
	config := loadConfig()

	logger := observability.NewZerologLogger(observability.LoggerConfig{
		Level:       observability.LogLevel(config.LogLevel),
		Format:      observability.LogFormatJSON,
		Service:     config.ServiceName,
		Version:     config.ServiceVersion,
		Environment: config.Environment,
	})

	logger.Info("starting catalog-service",
		observability.String("version", config.ServiceVersion),
		observability.String("environment", config.Environment),
	)

	metrics := observability.NewPrometheusMetrics("catalog", "service")

	dbPool, err := connectDatabase(config.DatabaseURL, logger)
	if err != nil {
		logger.Fatal("failed to connect to database", err)
	}
	defer dbPool.Close()

	natsConn, err := messaging.ConnectNATS(messaging.Config{
		URL:               config.NATSURL,
		ClientID:          config.ServiceName + "-" + config.InstanceID,
		MaxReconnects:     10,
		ReconnectWait:     2 * time.Second,
		ConnectionTimeout: 10 * time.Second,
	}, logger)
	if err != nil {
		logger.Fatal("failed to connect to NATS", err)
	}
	defer natsConn.Close()

	natsPublisher, err := messaging.NewNATSPublisher(natsConn, logger)
	if err != nil {
		logger.Fatal("failed to create NATS publisher", err)
	}

	txManager := postgresadapter.NewTransactionManager(dbPool)
	productRepo := postgresadapter.NewProductRepository(dbPool, logger)
	outboxPublisher := outbox.NewOutboxPublisher(dbPool, logger)

	createProductUC := app.NewCreateProductUseCase(productRepo, outboxPublisher, txManager, logger)
	updateAvailabilityUC := app.NewUpdateAvailabilityUseCase(productRepo, outboxPublisher, txManager, logger)
	getProductUC := app.NewGetProductUseCase(productRepo, logger)

	validator := security.NewGoPlaygroundValidator()
	httpHandler := httphandler.NewHandler(createProductUC, updateAvailabilityUC, getProductUC, validator, logger, metrics)

	router := httphandler.NewRouter(httpHandler, logger, metrics)

	poller := outbox.NewPoller(
		dbPool,
		natsPublisher,
		logger,
		metrics,
		outbox.PollerConfig{
			PollInterval: 100 * time.Millisecond,
			BatchSize:    100,
			MaxRetries:   3,
			Subject:      "catalog.events",
		},
	)

	pollerCtx, cancelPoller := context.WithCancel(context.Background())
	defer cancelPoller()

	go func() {
		if err := poller.Start(pollerCtx); err != nil && err != context.Canceled {
			logger.Error("outbox poller failed", err)
		}
	}()

	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", config.HTTPPort),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		logger.Info("HTTP server starting",
			observability.String("port", config.HTTPPort),
		)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("HTTP server failed", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")

	cancelPoller()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown failed", err)
	}

	logger.Info("server stopped gracefully")
}

type Config struct {
	ServiceName    string
	ServiceVersion string
	InstanceID     string
	Environment    string
	HTTPPort       string
	LogLevel       string
	DatabaseURL    string
	NATSURL        string
}

func loadConfig() Config {
	return Config{
		ServiceName:    getEnv("SERVICE_NAME", "catalog-service"),
		ServiceVersion: getEnv("SERVICE_VERSION", "0.1.0"),
		InstanceID:     getEnv("INSTANCE_ID", "1"),
		Environment:    getEnv("APP_ENV", "development"),
		HTTPPort:       getEnv("HTTP_PORT", "8080"),
		LogLevel:       getEnv("LOG_LEVEL", "debug"),
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/catalog_db?sslmode=disable"),
		NATSURL:        getEnv("NATS_URL", "nats://localhost:4222"),
	}
}

func connectDatabase(dsn string, logger observability.Logger) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database config: %w", err)
	}

	config.MaxConns = 50
	config.MinConns = 10
	config.MaxConnLifetime = time.Hour
	config.MaxConnIdleTime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.Info("connected to database",
		observability.Int("max_conns", int(config.MaxConns)),
		observability.Int("min_conns", int(config.MinConns)),
	)

	return pool, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
