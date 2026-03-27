package repository

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SettlementRepository struct {
	pool *pgxpool.Pool
}

func NewSettlementRepository(pool *pgxpool.Pool) *SettlementRepository {
	return &SettlementRepository{pool: pool}
}

func (r *SettlementRepository) TruncateForJob(ctx context.Context) error {
	_, err := r.pool.Exec(ctx, `TRUNCATE settlements`)
	return err
}

func (r *SettlementRepository) UpsertPartial(
	ctx context.Context,
	jobID uuid.UUID,
	merchantID uuid.UUID,
	day time.Time,
	grossCents, feeCents, netCents, txnCount int64,
) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO settlements (merchant_id, settlement_date, gross_cents, fee_cents, net_cents, txn_count, job_id)
		VALUES ($1, $2::date, $3, $4, $5, $6, $7)
		ON CONFLICT (merchant_id, settlement_date)
		DO UPDATE SET
			gross_cents = settlements.gross_cents + EXCLUDED.gross_cents,
			fee_cents = settlements.fee_cents + EXCLUDED.fee_cents,
			net_cents = settlements.net_cents + EXCLUDED.net_cents,
			txn_count = settlements.txn_count + EXCLUDED.txn_count,
			job_id = EXCLUDED.job_id
	`, merchantID, day, grossCents, feeCents, netCents, txnCount, jobID)
	if err != nil {
		return fmt.Errorf("upsert settlement: %w", err)
	}
	return nil
}

func (r *SettlementRepository) WriteJobCSV(ctx context.Context, jobID uuid.UUID, w io.Writer) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"merchant_id", "settlement_date", "gross_cents", "fee_cents", "net_cents", "txn_count"}); err != nil {
		return err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT merchant_id, settlement_date, gross_cents, fee_cents, net_cents, txn_count
		FROM settlements
		WHERE job_id = $1
		ORDER BY merchant_id, settlement_date
	`, jobID)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var mid uuid.UUID
		var day time.Time
		var gross, fee, net, txnCount int64
		if err := rows.Scan(&mid, &day, &gross, &fee, &net, &txnCount); err != nil {
			return err
		}
		if err := cw.Write([]string{
			mid.String(),
			day.Format("2006-01-02"),
			fmt.Sprintf("%d", gross),
			fmt.Sprintf("%d", fee),
			fmt.Sprintf("%d", net),
			fmt.Sprintf("%d", txnCount),
		}); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	cw.Flush()
	return cw.Error()
}
