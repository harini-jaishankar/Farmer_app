package services

import (
	"github.com/akshayrawat/Farmer_App/models"
	"github.com/jmoiron/sqlx"
)

type OrderService struct {
	DB *sqlx.DB
}

func NewOrderService(db *sqlx.DB) *OrderService {
	return &OrderService{DB: db}
}

func (s *OrderService) CreateOrder(o *models.Order) (*models.Order, error) {
	q := `INSERT INTO orders (buyer_id, total_amount, status) VALUES ($1,$2,$3)
RETURNING id, buyer_id, total_amount, status, created_at, updated_at`
	err := s.DB.Get(o, q, o.BuyerID, o.Total, o.Status)
	return o, err
}
