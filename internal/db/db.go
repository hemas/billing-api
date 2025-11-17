package db

import (
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

// ConnectDB connects to PostgreSQL and returns the DB handle
func ConnectDB() (*sqlx.DB, error) {
	// Replace these values with your actual DB credentials
	//connStr := "user=coding dbname=postgres sslmode=disable"

	db, err := sqlx.Connect("postgres", "user=postgres dbname=billingdb sslmode=disable")
	if err != nil {
		return nil, err
	}
	return db, nil
}
