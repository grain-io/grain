package main

import (
	"analytics/internal/db"
	"analytics/internal/entity"
	"analytics/internal/geoip"
	"analytics/internal/handler"
	"analytics/internal/repository"
	"analytics/internal/service"
	"context"
	"database/sql"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/gofiber/fiber/v3"
	logger2 "github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/joho/godotenv"

	_ "github.com/ClickHouse/clickhouse-go/v2"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type Config struct {
	Debug         bool          `env:"APP_DEBUG" envDefault:"true"`
	ServerPort    string        `env:"SERVER_PORT" envDefault:":3000"`
	ClickHouseDSN string        `env:"CLICKHOUSE_DSN" envDefault:"clickhouse://default@localhost:9000/analytics"`
	PostgresDSN   string        `env:"POSTGRES_DSN" envDefault:""`
	GeoIPCityDB   string        `env:"GEOIP_CITY_DB" envDefault:""`
	GeoIPASNDB    string        `env:"GEOIP_ASN_DB" envDefault:""`
	GeoIPISPDB    string        `env:"GEOIP_ISP_DB" envDefault:""`
	JWTSecret     string        `env:"JWT_SECRET" envDefault:"default-analytics-rbac-secret-key-change-in-production"`
	AdminEmail    string        `env:"ADMIN_EMAIL" envDefault:"admin@analytics.local"`
	AdminPassword string        `env:"ADMIN_PASSWORD" envDefault:""`
	BatchSize     int           `env:"BATCH_SIZE" envDefault:"1000"`
	BatchInterval time.Duration `env:"BATCH_INTERVAL" envDefault:"5s"`
}

const shutdownTimeout = 15 * time.Second

var closers []func() error

// @title Analytics API
// @version 1.0
// @description Функциональный сервис для сбора и анализа данных
//
// @host localhost:3000
// @BasePath /api/v1
func main() {
	if err := godotenv.Load(); err != nil {
		log.Panicf("failed to load env vars: %v", err)
	}

	cfg, err := env.ParseAs[Config]()
	if err != nil {
		panic(err)
	}

	logger := initLogger(cfg.Debug)
	slog.SetDefault(logger)

	chConn, err := db.NewClickhouse(cfg.ClickHouseDSN)
	if err != nil {
		log.Panicf("failed to initialize ClickHouse connection: %v", err)
	}
	closers = append(closers, chConn.Close)

	chSql, err := sql.Open("clickhouse", cfg.ClickHouseDSN)
	if err != nil {
		log.Panicf("failed to initialize ClickHouse SQL connection: %v", err)
	}
	closers = append(closers, chSql.Close)

	pgConn, err := sql.Open("pgx", cfg.PostgresDSN)
	if err != nil {
		log.Panicf("failed to initialize PostgreSQL connection: %v", err)
	}
	closers = append(closers, pgConn.Close)

	provider, err := db.NewMigrationProvider(chSql, pgConn)
	if err != nil {
		log.Panicf("failed to initialize migration provider: %v", err)
	}
	closers = append(closers, provider.Close)

	if err := provider.Migrate(context.Background()); err != nil {
		log.Panicf("failed to apply migrations: %v", err)
	}

	eventRepo := repository.NewEventRepository(chConn)
	userRepo := repository.NewPostgresUserRepository(pgConn)
	appRepo := repository.NewPostgresApplicationRepository(pgConn)

	var geoResolver geoip.Resolver
	if cfg.GeoIPCityDB != "" || cfg.GeoIPASNDB != "" || cfg.GeoIPISPDB != "" {
		var opts []geoip.MaxMindOption
		if cfg.GeoIPCityDB != "" {
			opts = append(opts, geoip.WithCityFile(cfg.GeoIPCityDB))
		}
		if cfg.GeoIPISPDB != "" {
			opts = append(opts, geoip.WithISPFile(cfg.GeoIPISPDB))
		}
		if cfg.GeoIPASNDB != "" {
			opts = append(opts, geoip.WithASNFile(cfg.GeoIPASNDB))
		}
		geoResolver, err = geoip.NewMaxMindResolver(opts...)
		if err != nil {
			slog.Error("Failed to initialize GeoIP resolver", "error", err)
		}
	} else {
		geoResolver = geoip.NewNoopResolver()
	}

	batcher := service.NewBatcher(eventRepo, cfg.BatchSize, cfg.BatchInterval)

	userService := service.NewUserService(userRepo, cfg.JWTSecret, 24*time.Hour)
	appService := service.NewApplicationService(appRepo)
	ingestService := service.NewIngesterService(batcher, geoResolver, appService)

	if cfg.AdminPassword != "" {
		_, err := userService.Register(context.Background(), cfg.AdminEmail, cfg.AdminPassword, "System Administrator", entity.RoleAdmin)
		if err != nil {
			slog.Warn("Failed to seed initial admin user", "error", err)
		} else {
			slog.Info("Initial admin user created", "email", cfg.AdminEmail)
		}
	}
	ingestHandler := handler.NewIngestHandler(ingestService)
	dashboardHandler := handler.NewDashboardHandler(provider, userService)
	authHandler := handler.NewAuthHandler(userService)
	userHandler := handler.NewUserHandler(userService)
	appHandler := handler.NewAppHandler(appService)

	app := fiber.New()
	app.Use(logger2.New())
	handler.RegisterRoutes(app, ingestHandler, dashboardHandler, authHandler, userHandler, appHandler)

	batcher.Start()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	listenErr := make(chan error, 1)
	go func() {
		listenErr <- app.Listen(cfg.ServerPort)
	}()

	select {
	case <-ctx.Done():
		slog.Info("Shutting down")
	case err := <-listenErr:
		slog.Error("Failed to start server", "error", err)
	}

	// Порядок важен: сначала перестаём принимать запросы, затем сбрасываем
	// буфер событий и только потом закрываем соединения с БД.
	if err := app.ShutdownWithTimeout(shutdownTimeout); err != nil {
		slog.Error("Failed to shutdown server", "error", err)
	}

	closeCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := batcher.Close(closeCtx); err != nil {
		slog.Error("Failed to flush events on shutdown", "error", err)
	}

	closeApp()
}

func closeApp() {
	for _, c := range closers {
		if err := c(); err != nil {
			slog.Error("Failed to close resource", "error", err)
		}
	}
}

func initLogger(debug bool) *slog.Logger {
	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}
	return slog.New(
		slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			AddSource: debug,
			Level:     level,
		}))
}
