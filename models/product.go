package models

import "time"

type Product struct {
	ID           string    `db:"id" json:"id"`
	FarmerID     string    `db:"farmer_id" json:"farmer_id"`
	Name         string    `db:"name" json:"name"`
	Quantity     int64     `db:"quantity" json:"quantity"`
	Unit         string    `db:"unit" json:"unit"`
	QualityGrade *string   `db:"quality_grade" json:"quality_grade,omitempty"`
	PricePerUnit float64   `db:"price_per_unit" json:"price_per_unit"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}
