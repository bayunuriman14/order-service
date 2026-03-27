package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/bayunuriman14/order-service/internal/config"
	"github.com/bayunuriman14/order-service/internal/handler"
	"github.com/bayunuriman14/order-service/internal/migrate"
	"github.com/bayunuriman14/order-service/internal/repository"
	"github.com/bayunuriman14/order-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, config.DatabaseURL())
	if err != nil {
		return fmt.Errorf("db pool: %w", err)
	}
	defer pool.Close()

	if os.Getenv("AUTO_MIGRATE") == "true" {
		dir := os.Getenv("MIGRATIONS_DIR")
		if dir == "" {
			dir = "migrations"
		}
		if err := migrate.Apply(ctx, pool, dir); err != nil {
			return fmt.Errorf("migrations: %w", err)
		}
	}

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("db ping: %w", err)
	}

	userRepo := repository.NewUserRepository(pool)
	orderRepo := repository.NewOrderRepository(pool)
	txRepo := repository.NewTransactionRepository(pool)
	settlementRepo := repository.NewSettlementRepository(pool)
	jobRepo := repository.NewJobRepository(pool)

	jobMgr := service.NewJobManager()
	authSvc := service.NewAuthService(userRepo)
	orderSvc := service.NewOrderService(orderRepo)
	settlementSvc := service.NewSettlementJobService(jobRepo, txRepo, settlementRepo, jobMgr)

	authH := handler.NewAuthHandler(authSvc)
	orderH := handler.NewOrderHandler(orderSvc)
	jobH := handler.NewJobHandler(jobRepo, settlementSvc, jobMgr)

	r := gin.Default()
	handler.RegisterRoutes(r, authH, orderH, jobH)

	srv := &http.Server{
		Addr:              ":" + config.Port(),
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
