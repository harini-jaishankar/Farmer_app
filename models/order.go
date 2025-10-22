package models

import "time"

type Order struct {
	ID         string    `db:"id" json:"id"`
	BuyerID    string    `db:"buyer_id" json:"buyer_id"`
	Total      float64   `db:"total_amount" json:"total_amount"`
	Status     string    `db:"status" json:"status"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
	UpdatedAt  time.Time `db:"updated_at" json:"updated_at"`
}
