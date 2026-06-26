package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type URLRepository interface {
	Create(ctx context.Context, code, url string) error
	Find(ctx context.Context, code string) (string, error)

	IncrementClicks(ctx context.Context, code string) error
}

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(dbPool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{
		db: dbPool,
	}
}
func (r *PostgresRepository) Create(ctx context.Context, code, url string) error {
	query := `INSERT INTO urls (short_code, original_url, created_at)
             VALUES($1, $2, NOW())
   `
	_, err := r.db.Exec(ctx, query, code, url)
	return err
}

func (r *PostgresRepository) Find(ctx context.Context, code string) (string, error) {
	query := `
	        SELECT original_url 
			FROM urls
			WHERE short_code = $1 
	`
	var url string
	err := r.db.QueryRow(ctx, query, code).Scan(&url)
	if err != nil {
		return "", err
	}
	return url, nil
}

func (r *PostgresRepository) IncrementClicks(ctx context.Context, code string) error {
	query := `
	     UPDATE urls
		 SET click_counts = click_count +1
		 WHERE short_code = $1
	`
	_, err := r.db.Exec(ctx, query, code)
	return err
}
