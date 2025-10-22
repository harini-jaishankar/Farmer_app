package services

import (
	"github.com/akshayrawat/Farmer_App/models"
	"github.com/jmoiron/sqlx"
)

type PaymentService struct {
	DB *sqlx.DB
}

func NewPaymentService(db *sqlx.DB) *PaymentService {
	return &PaymentService{DB: db}
}

func (s *PaymentService) CreatePayment(p *models.Payment) (*models.Payment, error) {
	q := `INSERT INTO payments (order_id, amount, method, status) VALUES ($1,$2,$3,$4)
RETURNING id, order_id, amount, method, status, created_at`
	err := s.DB.Get(p, q, p.OrderID, p.Amount, p.Method, p.Status)
	return p, err
}
