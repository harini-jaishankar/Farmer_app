package services

import (
	"github.com/jmoiron/sqlx"
)

type AggregationService struct {
	DB *sqlx.DB
}

func NewAggregationService(db *sqlx.DB) *AggregationService {
	return &AggregationService{DB: db}
}

func (s *AggregationService) AggregateOrder(orderID string) error {
	tx, err := s.DB.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()


	_, err = tx.Exec("UPDATE orders SET status='aggregated' WHERE id=$1", orderID)
	if err != nil {
		return err
	}

	return tx.Commit()
}
