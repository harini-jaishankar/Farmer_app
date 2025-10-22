package db

import (
	"github.com/jmoiron/sqlx"
)

func Seed(db *sqlx.DB) error {
	// Insert simple demo user and product
	_, err := db.Exec(`INSERT INTO users (email, password_hash, role) 
VALUES ('demo@farmer.test', 'seeded', 'farmer') ON CONFLICT DO NOTHING`)
	if err != nil {
		return err
	}
	_, err = db.Exec(`INSERT INTO groups (name, description) VALUES ('Demo Group', 'Seed group') ON CONFLICT DO NOTHING`)
	return err
}
