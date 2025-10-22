package models

import "time"

type Payment struct {
	ID        string     `db:"id" json:"id"`
	OrderID   string     `db:"order_id" json:"order_id"`
	Amount    float64    `db:"amount" json:"amount"`
	Method    string     `db:"method" json:"method"`
	Status    string     `db:"status" json:"status"`
	CreatedAt *time.Time `db:"created_at" json:"created_at,omitempty"`
}
