package db

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgPool() *pgxpool.Pool {

	dsn := "postgres://postgres:20030825@localhost:5432/shortener"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}
	er := pool.Ping(ctx)
	if er != nil {
		log.Fatal("DB Ping failed")
	}

	fmt.Println("DB connected successfully✅")
	return pool
}
