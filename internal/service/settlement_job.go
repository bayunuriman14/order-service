package service

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bayunuriman14/order-service/internal/config"
	"github.com/bayunuriman14/order-service/internal/model"
	"github.com/bayunuriman14/order-service/internal/repository"
	"github.com/google/uuid"
)

type Job struct {
	Rows []model.Transaction
}

type SettlementJobService struct {
	jobs         *repository.JobRepository
	txns         *repository.TransactionRepository
	settlements  *repository.SettlementRepository
	jobsMgr      *JobManager
	workerCount  int
	batchSize    int
	feeBPS       int
	csvOutputDir string
}

func NewSettlementJobService(
	jobs *repository.JobRepository,
	txns *repository.TransactionRepository,
	settlements *repository.SettlementRepository,
	jm *JobManager,
) *SettlementJobService {
	return &SettlementJobService{
		jobs:         jobs,
		txns:         txns,
		settlements:  settlements,
		jobsMgr:      jm,
		workerCount:  config.Workers(),
		batchSize:    clampBatchSize(config.BatchSize()),
		feeBPS:       config.SettlementFeeBPS(),
		csvOutputDir: "/tmp/settlements",
	}
}

func clampBatchSize(n int) int {
	const minB, maxB = 5000, 20000
	if n < minB {
		return minB
	}
	if n > maxB {
		return maxB
	}
	return n
}

func (s *SettlementJobService) StartSettlementJob(ctx context.Context) (*model.Job, error) {
	j, err := s.jobs.Create(ctx, "settlement")
	if err != nil {
		return nil, err
	}

	jobCtx, cancel := context.WithCancel(context.Background())
	s.jobsMgr.Register(j.ID, cancel)

	go func(jobID uuid.UUID) {
		defer cancel()
		defer s.jobsMgr.Unregister(jobID)

		if err := s.runSettlement(jobCtx, cancel, jobID); err != nil {
			if errors.Is(err, context.Canceled) {
				_ = s.jobs.MarkCancelled(context.Background(), jobID)
				return
			}
			_ = s.jobs.MarkFailed(context.Background(), jobID, err.Error())
		}
	}(j.ID)

	return j, nil
}

func (s *SettlementJobService) runSettlement(ctx context.Context, cancel context.CancelFunc, jobID uuid.UUID) error {
	total, err := s.txns.CountAll(ctx)
	if err != nil {
		return fmt.Errorf("count transactions: %w", err)
	}

	if err := s.jobs.MarkRunning(ctx, jobID, total); err != nil {
		return err
	}

	if err := s.settlements.TruncateForJob(ctx); err != nil {
		return fmt.Errorf("truncate settlements: %w", err)
	}

	if total == 0 {
		path, err := s.writeEmptyCSV(jobID)
		if err != nil {
			return err
		}
		return s.jobs.MarkCompleted(ctx, jobID, path)
	}

	workers := s.workerCount
	if workers < 1 {
		workers = 1
	}
	batchSize := s.batchSize

	jobQueue := make(chan Job, workers*2)
	var processed atomic.Int64

	var firstErr error
	var errMu sync.Mutex
	setErr := func(e error) {
		if e == nil {
			return
		}
		errMu.Lock()
		defer errMu.Unlock()
		if firstErr == nil {
			firstErr = e
		}
	}

	progressStop := make(chan struct{})
	go func() {
		t := time.NewTicker(400 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-progressStop:
				return
			case <-t.C:
				p := processed.Load()
				_ = s.jobs.UpdateProgress(context.Background(), jobID, p, total)
			}
		}
	}()

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case batch, ok := <-jobQueue:
					if !ok {
						return
					}
					if err := s.processBatch(ctx, jobID, batch.Rows); err != nil {
						setErr(err)
						cancel()
						return
					}
					processed.Add(int64(len(batch.Rows)))
				}
			}
		}()
	}

	go func() {
		defer close(jobQueue)
		var afterID int64
		for {
			if ctx.Err() != nil {
				return
			}
			rows, err := s.txns.ListBatch(ctx, afterID, batchSize)
			if err != nil {
				setErr(err)
				cancel()
				return
			}
			if len(rows) == 0 {
				return
			}
			afterID = rows[len(rows)-1].ID
			select {
			case <-ctx.Done():
				return
			case jobQueue <- Job{Rows: rows}:
			}
		}
	}()

	wg.Wait()
	close(progressStop)

	p := processed.Load()
	_ = s.jobs.UpdateProgress(context.Background(), jobID, p, total)

	errMu.Lock()
	errRun := firstErr
	errMu.Unlock()

	if errRun != nil {
		if errors.Is(errRun, context.Canceled) {
			return context.Canceled
		}
		return errRun
	}
	if ctx.Err() != nil {
		return context.Canceled
	}

	csvPath, err := s.exportSettlementsCSV(ctx, jobID)
	if err != nil {
		return err
	}
	return s.jobs.MarkCompleted(ctx, jobID, csvPath)
}

func (s *SettlementJobService) processBatch(ctx context.Context, jobID uuid.UUID, rows []model.Transaction) error {
	type key struct {
		m uuid.UUID
		d time.Time
	}
	type agg struct {
		gross, fee, net int64
		count           int64
	}

	bps := int64(s.feeBPS)
	totals := make(map[key]agg)

	for _, r := range rows {
		p := r.PaidAt.UTC()
		k := key{
			m: r.MerchantID,
			d: time.Date(p.Year(), p.Month(), p.Day(), 0, 0, 0, 0, time.UTC),
		}
		g := r.AmountCents
		fee := (g * bps) / 10000
		net := g - fee
		a := totals[k]
		a.gross += g
		a.fee += fee
		a.net += net
		a.count++
		totals[k] = a
	}

	for k, a := range totals {
		if err := s.settlements.UpsertPartial(ctx, jobID, k.m, k.d, a.gross, a.fee, a.net, a.count); err != nil {
			return err
		}
	}
	return nil
}

func (s *SettlementJobService) writeEmptyCSV(jobID uuid.UUID) (string, error) {
	if err := os.MkdirAll(s.csvOutputDir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(s.csvOutputDir, fmt.Sprintf("%s.csv", jobID.String()))
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	_ = w.Write([]string{"merchant_id", "settlement_date", "gross_cents", "fee_cents", "net_cents", "txn_count"})
	w.Flush()
	return path, w.Error()
}

func (s *SettlementJobService) exportSettlementsCSV(ctx context.Context, jobID uuid.UUID) (string, error) {
	if err := os.MkdirAll(s.csvOutputDir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(s.csvOutputDir, fmt.Sprintf("%s.csv", jobID.String()))
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	if err := s.settlements.WriteJobCSV(ctx, jobID, f); err != nil {
		return "", err
	}
	return path, nil
}
