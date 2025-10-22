package models

import "time"

type Farmer struct {
	ID        string     `db:"id" json:"id"`
	UserID    string     `db:"user_id" json:"user_id"`
	Name      *string    `db:"name" json:"name,omitempty"`
	Location  *string    `db:"location" json:"location,omitempty"`
	KYCStatus string     `db:"kyc_status" json:"kyc_status"`
	CreatedAt *time.Time `db:"created_at" json:"created_at,omitempty"`
}
