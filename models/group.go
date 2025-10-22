package models

import "time"

type Group struct {
	ID              string     `db:"id" json:"id"`
	Name            string     `db:"name" json:"name"`
	Description     *string    `db:"description" json:"description,omitempty"`
	CreatedBy       *string    `db:"created_by" json:"created_by,omitempty"`
	MinQtyThreshold int64      `db:"min_qty_threshold" json:"min_qty_threshold"`
	CreatedAt       *time.Time `db:"created_at" json:"created_at,omitempty"`
}
