package services

import (
	"errors"

	"github.com/akshayrawat/Farmer_App/models"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

// ProductService handles product CRUD and inventory ops.
type ProductService struct {
	DB *sqlx.DB
}

func NewProductService(db *sqlx.DB) *ProductService {
	return &ProductService{DB: db}
}

func (s *ProductService) Create(p *models.Product) (*models.Product, error) {
	q := `INSERT INTO products (farmer_id, name, quantity, unit, quality_grade, price_per_unit)
VALUES ($1,$2,$3,$4,$5,$6)
RETURNING id, farmer_id, name, quantity, unit, quality_grade, price_per_unit, created_at, updated_at`
	if err := s.DB.Get(p, q, p.FarmerID, p.Name, p.Quantity, p.Unit, p.QualityGrade, p.PricePerUnit); err != nil {
		// beautify common pg errors
		if pgErr, ok := err.(*pq.Error); ok {
			return nil, errors.New(pgErr.Message)
		}
		return nil, err
	}
	return p, nil
}

func (s *ProductService) GetByID(id string) (*models.Product, error) {
	var p models.Product
	err := s.DB.Get(&p, "SELECT id, farmer_id, name, quantity, unit, quality_grade, price_per_unit, created_at, updated_at FROM products WHERE id=$1", id)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *ProductService) List(limit int) ([]models.Product, error) {
	var out []models.Product
	if limit <= 0 {
		limit = 100
	}
	err := s.DB.Select(&out, "SELECT id, farmer_id, name, quantity, unit, quality_grade, price_per_unit, created_at, updated_at FROM products LIMIT $1", limit)
	return out, err
}

func (s *ProductService) Update(p *models.Product) (*models.Product, error) {
	q := `UPDATE products SET name=$1, quantity=$2, unit=$3, quality_grade=$4, price_per_unit=$5, updated_at=now() WHERE id=$6
RETURNING id, farmer_id, name, quantity, unit, quality_grade, price_per_unit, created_at, updated_at`
	if err := s.DB.Get(p, q, p.Name, p.Quantity, p.Unit, p.QualityGrade, p.PricePerUnit, p.ID); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *ProductService) Delete(id string) error {
	_, err := s.DB.Exec("DELETE FROM products WHERE id=$1", id)
	return err
}

func (s *ProductService) ReserveQuantity(productID string, qty int64) error {
	tx, err := s.DB.Beginx()
	if err != nil {
		return err
	}
	defer func() {
		// rollback if still open
		_ = tx.Rollback()
	}()

	// Lock row FOR UPDATE
	var current int64
	if err := tx.Get(&current, "SELECT quantity FROM products WHERE id=$1 FOR UPDATE", productID); err != nil {
		return err
	}
	if current < qty {
		return errors.New("insufficient quantity")
	}
	newQty := current - qty
	if _, err := tx.Exec("UPDATE products SET quantity=$1, updated_at=now() WHERE id=$2", newQty, productID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}
