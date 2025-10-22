package services

import (
	"github.com/akshayrawat/Farmer_App/models"
	"github.com/jmoiron/sqlx"
)

type GroupService struct {
	DB *sqlx.DB
}

func NewGroupService(db *sqlx.DB) *GroupService {
	return &GroupService{DB: db}
}

func (s *GroupService) Create(g *models.Group) (*models.Group, error) {
	q := `INSERT INTO groups (name, description, created_by, min_qty_threshold) VALUES ($1,$2,$3,$4) RETURNING id, name, description, created_by, min_qty_threshold, created_at`
	err := s.DB.Get(g, q, g.Name, g.Description, g.CreatedBy, g.MinQtyThreshold)
	return g, err
}

func (s *GroupService) List(limit int) ([]models.Group, error) {
	var out []models.Group
	err := s.DB.Select(&out, "SELECT id, name, description, created_by, min_qty_threshold, created_at FROM groups LIMIT $1", limit)
	return out, err
}
