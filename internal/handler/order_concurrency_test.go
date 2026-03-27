package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/bayunuriman14/order-service/internal/handler"
	"github.com/bayunuriman14/order-service/internal/migrate"
	"github.com/bayunuriman14/order-service/internal/repository"
	"github.com/bayunuriman14/order-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var product1UUID = uuid.MustParse("00000000-0000-0000-0000-000000000001")

const (
	concurrencyWorkers   = 500
	expectedStock        = 100
	expectedCreated      = 100
	expectedInsufficient = 400
)

func TestOrderConcurrency(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to a dedicated Postgres database URL (see README Integration test section)")
	}

	ctx := context.Background()
	if err := migrate.EnsureDatabase(ctx, dsn); err != nil {
		t.Fatalf("ensure database exists: %v", err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := resetPublicSchema(ctx, pool); err != nil {
		t.Fatalf("reset schema: %v", err)
	}

	_, file, _, _ := runtime.Caller(0)
	migDir := migrate.DirFromTestFile(file)
	if err := migrate.Apply(ctx, pool, migDir); err != nil {
		t.Fatalf("migrations: %v", err)
	}

	if err := seedSingleProduct(ctx, pool, product1UUID, expectedStock); err != nil {
		t.Fatalf("seed product: %v", err)
	}

	gin.SetMode(gin.TestMode)
	orderRepo := repository.NewOrderRepository(pool)
	orderSvc := service.NewOrderService(orderRepo)
	orderH := handler.NewOrderHandler(orderSvc)
	r := gin.New()
	r.Use(gin.Recovery())
	r.POST("/orders", orderH.Create)

	var created atomic.Int64
	var insufficient atomic.Int64
	var other atomic.Int64
	var reqStartSeq atomic.Int64

	var first409 sync.Once

	var wg sync.WaitGroup
	body := []byte(`{"product_id":"` + product1UUID.String() + `","quantity":1}`)

	for i := 0; i < concurrencyWorkers; i++ {
		wg.Add(1)
		go func(buyer int) {
			defer wg.Done()

			startSeq := reqStartSeq.Add(1)
			if startSeq == 101 {
				t.Logf("buyer %d: start order #%d — request beginning (101st request to start; watch result below for when stock exhaustion surfaces)", buyer, startSeq)
			}

			req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req = req.WithContext(ctx)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			code := w.Code
			switch code {
			case http.StatusCreated:
				n := created.Add(1)
				t.Logf("buyer %d | start #%d | HTTP %d Created | success count so far: %d", buyer, startSeq, code, n)
			case http.StatusConflict:
				var resp map[string]string
				_ = json.Unmarshal(w.Body.Bytes(), &resp)
				if resp["error"] == "insufficient stock" {
					n := insufficient.Add(1)
					t.Logf("buyer %d | start #%d | HTTP %d Conflict | insufficient stock — failed as expected due to stock exhaustion | oos count so far: %d", buyer, startSeq, code, n)
					first409.Do(func() {
						t.Logf(">>> first insufficient-stock (409) response observed: buyer %d, start order #%d (stock already exhausted by earlier successes)", buyer, startSeq)
					})
				} else {
					other.Add(1)
					t.Logf("buyer %d | start #%d | HTTP %d Conflict | unexpected error body: %v", buyer, startSeq, code, resp)
				}
			default:
				other.Add(1)
				t.Logf("buyer %d | start #%d | HTTP %d | unexpected status", buyer, startSeq, code)
			}

			if startSeq == 101 {
				t.Logf("buyer %d: start order #101 completed with HTTP %d (see line above for outcome)", buyer, code)
			}
		}(i)
	}
	wg.Wait()

	t.Logf("Summary: Total Success: %d, Total Out of Stock: %d, Others: %d",
		created.Load(), insufficient.Load(), other.Load())

	if created.Load() != expectedCreated {
		t.Fatalf("successful responses (201): got %d want %d", created.Load(), expectedCreated)
	}
	if insufficient.Load() != expectedInsufficient {
		t.Fatalf("insufficient stock responses (409): got %d want %d (other status=%d)",
			insufficient.Load(), expectedInsufficient, other.Load())
	}
	if other.Load() != 0 {
		t.Fatalf("unexpected non-201/409 responses: %d", other.Load())
	}

	var stock int64
	if err := pool.QueryRow(ctx, `SELECT stock FROM products WHERE id = $1`, product1UUID).Scan(&stock); err != nil {
		t.Fatalf("query stock: %v", err)
	}
	if stock != 0 {
		t.Fatalf("final product stock: got %d want 0", stock)
	}

	var orderCount int64
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM orders WHERE product_id = $1`, product1UUID).Scan(&orderCount); err != nil {
		t.Fatalf("count orders: %v", err)
	}
	if orderCount != expectedCreated {
		t.Fatalf("orders row count: got %d want %d", orderCount, expectedCreated)
	}
}

func resetPublicSchema(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, `DROP SCHEMA IF EXISTS public CASCADE`); err != nil {
		return err
	}
	_, err := pool.Exec(ctx, `CREATE SCHEMA public`)
	return err
}

func seedSingleProduct(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID, stock int64) error {
	if _, err := pool.Exec(ctx, `TRUNCATE orders CASCADE`); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `DELETE FROM products`); err != nil {
		return err
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO products (id, name, stock)
		VALUES ($1, 'concurrency test product', $2)
	`, id, stock)
	return err
}
