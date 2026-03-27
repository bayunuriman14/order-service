package model

import (
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Stock int64     `json:"stock"`
}

type Order struct {
	ID        uuid.UUID `json:"id"`
	ProductID uuid.UUID `json:"product_id"`
	Quantity  int64     `json:"quantity"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type Transaction struct {
	ID          int64     `json:"id"`
	MerchantID  uuid.UUID `json:"merchant_id"`
	AmountCents int64     `json:"amount_cents"`
	TxnDate     time.Time `json:"txn_date"`
	PaidAt      time.Time `json:"paid_at"`
}

type Settlement struct {
	MerchantID     uuid.UUID `json:"merchant_id"`
	SettlementDate time.Time `json:"settlement_date"`
	GrossCents     int64     `json:"gross_cents"`
	FeeCents       int64     `json:"fee_cents"`
	NetCents       int64     `json:"net_cents"`
	TxnCount       int64     `json:"txn_count"`
	JobID          uuid.UUID `json:"job_id,omitempty"`
}

type JobStatus string

const (
	JobPending   JobStatus = "pending"
	JobRunning   JobStatus = "running"
	JobCompleted JobStatus = "completed"
	JobFailed    JobStatus = "failed"
	JobCancelled JobStatus = "cancelled"
)

type Job struct {
	ID              uuid.UUID  `json:"id"`
	Type            string     `json:"type"`
	Status          JobStatus  `json:"status"`
	ProgressPercent int        `json:"progress_percent"`
	TotalRows       int64      `json:"total_rows"`
	ProcessedRows   int64      `json:"processed_rows"`
	CSVDownloadPath *string    `json:"-"`
	DownloadURL     *string    `json:"download_url,omitempty"`
	ErrorMessage    *string    `json:"error_message,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
}

type CreateOrderRequest struct {
	ProductID uuid.UUID `json:"product_id" binding:"required"`
	Quantity  int64     `json:"quantity" binding:"required,min=1"`
}

type CreateOrderResponse struct {
	OrderID uuid.UUID `json:"order_id"`
	Status  string    `json:"status"`
}

type StartSettlementJobResponse struct {
	JobID uuid.UUID `json:"job_id"`
}

type User struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"-"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}
