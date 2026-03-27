package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/bayunuriman14/order-service/internal/config"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	totalRows    = 1_000_000
	batchSize    = 8_000
	numMerchants = 16
	progressStep = 100_000
)

func merchantIDs() []uuid.UUID {
	out := make([]uuid.UUID, 0, numMerchants)
	for i := 0; i < numMerchants; i++ {
		u := uuid.MustParse(fmt.Sprintf("a0000000-0000-4000-8000-%012d", i))
		out = append(out, u)
	}
	return out
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx := context.Background()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = config.DatabaseURL()
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("pgxpool: %w", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping: %w", err)
	}

	truncateFirst := os.Getenv("SEED_TRUNCATE") != "false"
	if truncateFirst {
		log.Println("truncating transactions (set SEED_TRUNCATE=false to append instead)")
		if _, err := pool.Exec(ctx, `TRUNCATE TABLE transactions RESTART IDENTITY`); err != nil {
			return fmt.Errorf("truncate: %w", err)
		}
	}

	merchants := merchantIDs()
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	day0 := time.Now().UTC().Truncate(24 * time.Hour)

	log.Printf("inserting %d rows in batches of %d via CopyFrom…", totalRows, batchSize)

	var inserted int64
	cols := []string{"merchant_id", "amount_cents", "txn_date", "paid_at"}

	for offset := 0; offset < totalRows; offset += batchSize {
		n := batchSize
		if offset+n > totalRows {
			n = totalRows - offset
		}

		_, err := pool.CopyFrom(
			ctx,
			pgx.Identifier{"transactions"},
			cols,
			pgx.CopyFromSlice(n, func(i int) ([]any, error) {
				m := merchants[rng.Intn(len(merchants))]
				amount := int64(rng.Intn(999_999) + 1)
				dayOff := rng.Intn(60)
				txnDate := day0.AddDate(0, 0, -dayOff)
				paidAt := time.Date(txnDate.Year(), txnDate.Month(), txnDate.Day(), 0, 0, 0, 0, time.UTC)
				return []any{m, amount, txnDate, paidAt}, nil
			}),
		)
		if err != nil {
			return fmt.Errorf("copyfrom at offset %d: %w", offset, err)
		}

		inserted += int64(n)
		if inserted%progressStep == 0 || inserted == int64(totalRows) {
			log.Printf("inserted %d / %d rows (%.1f%%)", inserted, totalRows, 100*float64(inserted)/float64(totalRows))
		}
	}

	log.Printf("done: %d rows in transactions", inserted)
	return nil
}
