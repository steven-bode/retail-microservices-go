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

	"github.com/stevenbode/softserve/internal/platform/messaging"
	"github.com/stevenbode/softserve/internal/platform/observability"
	"github.com/stevenbode/softserve/internal/platform/security"
	"github.com/stevenbode/softserve/internal/pricing/adapters/consumer"
	httphandler "github.com/stevenbode/softserve/internal/pricing/adapters/http"
	postgresadapter "github.com/stevenbode/softserve/internal/pricing/adapters/postgres"
	"github.com/stevenbode/softserve/internal/pricing/app"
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

	logger.Info("starting pricing-service",
		observability.String("version", config.ServiceVersion),
		observability.String("environment", config.Environment),
	)

	metrics := observability.NewPrometheusMetrics("pricing", "service")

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

	snapshotRepo := postgresadapter.NewProductSnapshotRepository(dbPool, logger)
	ruleRepo := postgresadapter.NewPriceRuleRepository(dbPool, logger)
	inboxRepo := postgresadapter.NewInboxRepository(dbPool, logger)

	calculatePriceUC := app.NewCalculatePriceUseCase(snapshotRepo, ruleRepo, logger)

	validator := security.NewGoPlaygroundValidator()
	httpHandler := httphandler.NewHandler(calculatePriceUC, validator, logger, metrics)

	router := httphandler.NewRouter(httpHandler, logger, metrics)

	eventConsumer, err := consumer.NewNATSConsumer(natsConn, logger)
	if err != nil {
		logger.Fatal("failed to create event consumer", err)
	}
	defer eventConsumer.Close()

	catalogEventHandler := consumer.NewCatalogEventHandler(dbPool, snapshotRepo, inboxRepo, logger, metrics)

	consumerCtx, cancelConsumer := context.WithCancel(context.Background())
	defer cancelConsumer()

	go func() {
		if err := eventConsumer.Subscribe(consumerCtx, catalogEventHandler); err != nil && err != context.Canceled {
			logger.Error("event consumer failed", err)
		}
	}()

	logger.Info("event consumer started")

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

	cancelConsumer()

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
		ServiceName:    getEnv("SERVICE_NAME", "pricing-service"),
		ServiceVersion: getEnv("SERVICE_VERSION", "0.1.0"),
		InstanceID:     getEnv("INSTANCE_ID", "1"),
		Environment:    getEnv("APP_ENV", "development"),
		HTTPPort:       getEnv("HTTP_PORT", "8081"),
		LogLevel:       getEnv("LOG_LEVEL", "debug"),
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5433/pricing_db?sslmode=disable"),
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
