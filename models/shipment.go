package models

import "time"

type Shipment struct {
	ID            string     `db:"id" json:"id"`
	AggregationID string     `db:"aggregation_id" json:"aggregation_id"`
	CarrierInfo   *string    `db:"carrier_info" json:"carrier_info,omitempty"`
	TrackingNo    *string    `db:"tracking_number" json:"tracking_number,omitempty"`
	Status        string     `db:"status" json:"status"`
	CreatedAt     *time.Time `db:"created_at" json:"created_at,omitempty"`
}
