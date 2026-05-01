package db

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"
	pgxvector "github.com/pgvector/pgvector-go/pgx"
)

type Food struct {
	Name        string
	Description string
	Similarity  float64
}

func Connect(ctx context.Context) (*pgxpool.Pool, error) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable not set")
	}

	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parsing database URL: %w", err)
	}

	config.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		return pgxvector.RegisterTypes(ctx, conn)
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("creating pool: %w", err)
	}

	return pool, nil
}

// EnableExtensions creates the vector and vectorscale extensions using a plain
// connection so that RegisterTypes (which requires vector to already exist) can
// succeed when the pool is opened afterward.
func EnableExtensions(ctx context.Context, url string) error {
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		return fmt.Errorf("connecting: %w", err)
	}
	defer conn.Close(ctx)

	_, err = conn.Exec(ctx, `
		CREATE EXTENSION IF NOT EXISTS vector;
		CREATE EXTENSION IF NOT EXISTS vectorscale CASCADE;
	`)
	return err
}

func Setup(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		DROP TABLE IF EXISTS foods;

		CREATE TABLE foods (
			id          SERIAL PRIMARY KEY,
			name        TEXT NOT NULL,
			description TEXT NOT NULL,
			embedding   vector(768)
		);

		CREATE INDEX ON foods USING diskann (embedding vector_cosine_ops);
	`)
	return err
}

func InsertFood(ctx context.Context, pool *pgxpool.Pool, name, description string, embedding []float32) error {
	_, err := pool.Exec(ctx,
		`INSERT INTO foods (name, description, embedding) VALUES ($1, $2, $3)`,
		name, description, pgvector.NewVector(embedding),
	)
	return err
}

func SearchFoods(ctx context.Context, pool *pgxpool.Pool, embedding []float32, limit int) ([]Food, error) {
	rows, err := pool.Query(ctx, `
		SELECT name, description, 1 - (embedding <=> $1) AS similarity
		FROM foods
		ORDER BY embedding <=> $1
		LIMIT $2
	`, pgvector.NewVector(embedding), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var foods []Food
	for rows.Next() {
		var f Food
		if err := rows.Scan(&f.Name, &f.Description, &f.Similarity); err != nil {
			return nil, err
		}
		foods = append(foods, f)
	}
	return foods, rows.Err()
}
