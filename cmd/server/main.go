package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/yourname/go.Prototype/internal/config"
	"github.com/yourname/go.Prototype/internal/database"
	"github.com/yourname/go.Prototype/internal/domain/order"
	"github.com/yourname/go.Prototype/internal/domain/payment"
	"github.com/yourname/go.Prototype/internal/domain/user"
	"github.com/yourname/go.Prototype/internal/server"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := database.Connect(
		ctx,
		cfg.Database.URL,
		cfg.Database.MaxOpenConns,
		cfg.Database.MaxIdleConns,
		cfg.Database.ConnMaxLifetimeMin,
	)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	srv := server.New(&cfg.Server, logger)

	userRepo := user.NewRepository(pool)
	userSvc := user.NewService(userRepo)
	userH := user.NewHandler(userSvc)
	userH.Register(srv.Router())

	orderRepo := order.NewRepository(pool)
	orderSvc := order.NewService(orderRepo)
	orderH := order.NewHandler(orderSvc)
	orderH.Register(srv.Router())

	paymentRepo := payment.NewRepository(pool)
	paymentSvc := payment.NewService(paymentRepo)
	paymentH := payment.NewHandler(paymentSvc)
	paymentH.Register(srv.Router())

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := srv.Start(); err != nil {
			logger.Error("server error", "error", err)
			cancel()
		}
	}()

	select {
	case <-quit:
		logger.Info("shutting down...")
	case <-ctx.Done():
	}

	if err := srv.Shutdown(context.Background()); err != nil {
		logger.Error("shutdown error", "error", err)
	}
}
