package services

import (
	"github.com/akshayrawat/Farmer_App/models"
	"github.com/jmoiron/sqlx"
)

type FarmerService struct {
	DB *sqlx.DB
}

func NewFarmerService(db *sqlx.DB) *FarmerService {
	return &FarmerService{DB: db}
}

func (s *FarmerService) CreateProfile(f *models.Farmer) (*models.Farmer, error) {
	q := `INSERT INTO farmers (user_id, name, location) VALUES ($1,$2,$3) RETURNING id, user_id, name, location, kyc_status, created_at`
	err := s.DB.Get(f, q, f.UserID, f.Name, f.Location)
	return f, err
}

func (s *FarmerService) GetByUserID(userID string) (*models.Farmer, error) {
	var f models.Farmer
	if err := s.DB.Get(&f, "SELECT id, user_id, name, location, kyc_status, created_at FROM farmers WHERE user_id=$1", userID); err != nil {
		return nil, err
	}
	return &f, nil
}
