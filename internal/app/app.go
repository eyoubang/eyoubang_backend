package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"errands-backend/internal/auth"
	"errands-backend/internal/config"
	"errands-backend/internal/handler"
	"errands-backend/internal/infra"
	"errands-backend/internal/model"
	"errands-backend/internal/repository"
	"errands-backend/internal/service"
	"errands-backend/pkg/logger"

	"github.com/redis/go-redis/v9"
	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const (
	dependencyStartupTimeout = 90 * time.Second
	dependencyRetryInterval  = 2 * time.Second
)

type Application struct {
	Config    *config.Config
	Logger    *zap.Logger
	DB        *gorm.DB
	Redis     *redis.Client
	JWT       *auth.JWT
	Publisher infra.Publisher
	Cron      *cron.Cron
}

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	lg, err := logger.New()
	if err != nil {
		return err
	}
	defer lg.Sync()

	var db *gorm.DB
	if err = waitForDependency("mysql", lg, func() error {
		var connErr error
		db, connErr = infra.NewDB(cfg.MySQLDSN)
		return connErr
	}); err != nil {
		return err
	}
	var rd *redis.Client
	if err = waitForDependency("redis", lg, func() error {
		var connErr error
		rd, connErr = infra.NewRedis(cfg.RedisAddr, cfg.RedisPass, cfg.RedisDB)
		return connErr
	}); err != nil {
		return err
	}
	pub, err := infra.NewPublisher(cfg.RabbitMQURL)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(cfg.UploadDir, 0755); err != nil {
		return err
	}

	app := &Application{
		Config:    cfg,
		Logger:    lg,
		DB:        db,
		Redis:     rd,
		JWT:       auth.New(cfg.JWTSecret),
		Publisher: pub,
		Cron:      cron.New(cron.WithSeconds()),
	}
	if err = app.migrate(); err != nil {
		return err
	}

	// Layered Architecture Initialization
	repos := repository.NewRepositories(app.DB, app.Redis)
	services := service.NewServices(service.Deps{
		Repos:     repos,
		Redis:     app.Redis,
		JWT:       app.JWT,
		Publisher: app.Publisher,
		Logger:    app.Logger,
		Config: service.Config{
			UploadDir:             app.Config.UploadDir,
			PaymentCallbackSecret: app.Config.PaymentCallbackSecret,
		},
	})
	handlers := handler.NewHandler(services)
	router := handler.NewRouter(handlers, app.DB, app.Redis, app.JWT)

	// Cron Jobs (To be refactored into service job)
	// app.Cron.AddFunc(cfg.OrderTimeout, func() {
	// 	 services.Order.CancelTimeoutOrders()
	// })
	// app.Cron.Start()
	// defer app.Cron.Stop()

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.AppPort),
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	lg.Info("server started", zap.Int("port", cfg.AppPort))
	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		return err
	case <-stop:
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		lg.Info("server shutting down")
		return srv.Shutdown(ctx)
	}
}

func (a *Application) migrate() error {
	return a.DB.AutoMigrate(
		&model.User{},
		&model.Address{},
		&model.CourierProfile{},
		&model.Order{},
		&model.Payment{},
		&model.ChatMessage{},
		&model.Notification{},
		&model.Feedback{},
		&model.Review{},
		&model.OrderEvent{},
		&model.WalletTransaction{},
		&model.WalletOperation{},
	)
}

func waitForDependency(name string, logger *zap.Logger, connect func() error) error {
	deadline := time.Now().Add(dependencyStartupTimeout)
	attempt := 1
	var lastErr error

	for {
		if err := connect(); err == nil {
			return nil
		} else {
			lastErr = err
		}

		if time.Now().Add(dependencyRetryInterval).After(deadline) {
			return fmt.Errorf("wait for %s failed: %w", name, lastErr)
		}

		logger.Warn("dependency not ready",
			zap.String("dependency", name),
			zap.Int("attempt", attempt),
			zap.Error(lastErr),
		)
		attempt++
		time.Sleep(dependencyRetryInterval)
	}
}
