package server

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/go-redis/redis/v8"
	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
	"gorm.io/gorm"

	"github.com/DoWithLogic/golang-clean-architecture/config"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/app_echo"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/datasources"
	appRedis "github.com/DoWithLogic/golang-clean-architecture/pkg/redis"
)

type Server struct {
	db          *gorm.DB      // Database connection.
	echo        *echo.Echo    // Echo HTTP server instance.
	cfg         config.Config // Configuration settings for the application.
	redisClient *redis.Client // Redis connection.
}

func NewServer(ctx context.Context, cfg config.Config) (*Server, error) {
	db, err := datasources.NewMySQLDB(ctx, cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("init mysql: %w", err)
	}

	serverOpts := []app_echo.EchoOptionFn{}
	if cfg.Observability.Enable {
		serverOpts = append(serverOpts, app_echo.WithTracing(cfg.App.Name))
	}

	return &Server{
		db:          db,
		echo:        cfg.Server.New(serverOpts...),
		cfg:         cfg,
		redisClient: appRedis.NewRedisClient(ctx, cfg.Redis),
	}, nil
}

func (s *Server) Run() error {
	if err := s.setup(); err != nil {
		return err
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		<-quit
		log.Info("Server is shutting down...")

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if s.db != nil {
			if sqlDB, err := s.db.DB(); err == nil {
				if err := sqlDB.Close(); err != nil {
					log.Warn("Failed to close database connection: ", err)
				}
			}
		}

		if s.redisClient != nil {
			if err := s.redisClient.Close(); err != nil {
				log.Warn("Failed to close redis connection: ", err)
			}
		}

		if err := s.echo.Shutdown(ctx); err != nil {
			log.Warn("Failed to shutdown HTTP server gracefully: ", err)
		}
	}()

	return s.echo.Start(fmt.Sprintf(":%s", s.cfg.Server.Port))
}
