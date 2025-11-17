package models

import "time"

type Usage struct {
	ID        int       `db:"id" json:"id"`
	UserID    int       `db:"user_id" json:"user_id"`
	Resource  string    `db:"resource" json:"resource"`
	Amount    float64   `db:"amount" json:"amount"`
	Unit      string    `db:"unit" json:"unit"`
	Timestamp time.Time `db:"timestamp" json:"timestamp"`
}

type UsageResponse struct {
	UserID     int     `json:"user_id"`
	TotalUsage float64 `json:"total_usage"`
}

type BillingResponse struct {
	UserID    int                `json:"user_id"`
	TotalCost float64            `json:"total_cost"`
	Breakdown map[string]float64 `json:"breakdown"` // e.g., usage_type → total
}
