package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

func ConnectDB() {
	databaseUrl := "postgres://postgres:Della@123@localhost:5432/tododb"

	config, err := pgxpool.ParseConfig(databaseUrl)
	if err != nil {
		panic("❌ Failed to parse database URL")
	}

	dbpool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		panic("❌ Unable to connect to database: " + err.Error())
	}

	err = dbpool.Ping(context.Background())
	if err != nil {
		panic("❌ Cannot ping database: " + err.Error())
	}

	fmt.Println("✅ Connected to PostgreSQL")
	DB = dbpool
}
