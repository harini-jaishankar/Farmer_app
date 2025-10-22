package services

import (
	"database/sql"
	"errors"

	"github.com/akshayrawat/Farmer_App/auth"
	"github.com/akshayrawat/Farmer_App/models"

	"github.com/jmoiron/sqlx"
)

type UserService struct {
    DB *sqlx.DB
}

func NewUserService(db *sqlx.DB) *UserService {
    return &UserService{DB: db}
}

func (s *UserService) CreateUser(email, password, role string) (*models.User, error) {
    var exists int
    err := s.DB.Get(&exists, "SELECT 1 FROM users WHERE email=$1", email)
    if err == nil && exists == 1 {
        return nil, errors.New("email already registered")
    }
    if err != nil && err != sql.ErrNoRows {
        return nil, err
    }

    pwdHash, err := auth.HashPassword(password)
    if err != nil {
        return nil, err
    }

    user := &models.User{
        Email:        email,
        PasswordHash: pwdHash,
        Role:         role,
    }
    // insert user and return
    q := `INSERT INTO users (email, password_hash, role) VALUES ($1, $2, $3) RETURNING id, email, role, created_at, updated_at`
    err = s.DB.Get(user, q, user.Email, user.PasswordHash, user.Role)
    if err != nil {
        return nil, err
    }
    return user, nil
}

func (s *UserService) Authenticate(email, password string) (*models.User, error) {
    user := &models.User{}
    err := s.DB.Get(user, "SELECT id, email, password_hash, role, created_at, updated_at FROM users WHERE email=$1", email)
    if err != nil {
        return nil, err
    }
    if !auth.CheckPasswordHash(user.PasswordHash, password) {
        return nil, errors.New("invalid credentials")
    }
    return user, nil
}