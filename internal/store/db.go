package store

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/qinyul/go-url-shortener/internal/shortener"
)

type Store struct {
	Pool  *pgxpool.Pool
	redis *Cache
}

func NewStore(ctx context.Context, dbConnStr string, cache *Cache) (*Store, error) {
	pool, err := pgxpool.New(ctx, dbConnStr)

	if err != nil {
		return nil, fmt.Errorf("unable to connect to database: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	return &Store{Pool: pool, redis: cache}, nil
}

func (s *Store) SaveURL(ctx context.Context, originalURL string) (string, error) {
	var id uint64
	var code sql.NullString

	// ATOMIC UPSERT: try to insert, if exists just return the existing ID
	query := `
		INSERT INTO urls (original_url)
		VALUES ($1)
		ON CONFLICT (original_url) DO UPDATE SET original_url = EXCLUDED.original_url
		RETURNING id,short_code
	`
	err := s.Pool.QueryRow(ctx, query, originalURL).Scan(&id, &code)

	if err != nil {
		return "", fmt.Errorf("upsert failed: %w", err)
	}

	if code.Valid {
		slog.Info("URL already exists, returning existing code", "code", code.String)
		return code.String, nil
	}

	newCode := shortener.Encode(id)

	_, err = s.Pool.Exec(ctx, "UPDATE urls SET short_code = $1 WHERE id = $2 AND short_code IS NULL", newCode, id)

	if err != nil {
		return "", fmt.Errorf("update code failed: %w", err)
	}

	// async redis set dont make user await for redis

	go func() {
		rediCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)

		defer cancel()

		if err := s.redis.Set(rediCtx, newCode, originalURL); err != nil {
			slog.Error("failed to save short url to redis",
				"code", newCode,
				"error", err,
			)
		}
	}()

	slog.Info("save url success returning code", "code", newCode)
	return newCode, nil
}

func (s *Store) GetURL(ctx context.Context, code string) (string, error) {
	originalURL, err := s.redis.Get(ctx, code)

	if err == nil && originalURL != "" {
		slog.Info("redis hit returning original url", "code", code)
		return originalURL, nil
	}

	id, err := shortener.Decode(code)

	if err != nil {
		slog.Warn("invalid code format", "code", code, "error", err)
		return "", fmt.Errorf("invalid code: %w", err)
	}

	dbCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	query := `SELECT original_url FROM urls WHERE id = $1`

	err = s.Pool.QueryRow(dbCtx, query, id).Scan(&originalURL)
	if err != nil {
		slog.Error("database fetch failed", "id", id, "error", err)
		return "", err
	}

	go func() {
		// Use Background context because the request context might cancel before Redis finishes
		bgCtx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		if err := s.redis.Set(bgCtx, code, originalURL); err != nil {
			slog.Error("backfill redis failed", "code", code, "error", err)
		}
	}()

	slog.Info("Returning original url", "code", code)
	return originalURL, nil
}

func (s *Store) Close() {
	s.Pool.Close()
}
