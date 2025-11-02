package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/just/securepaste/internal/models"
)

type Store struct {
	DB *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{DB: db}
}

func (s *Store) Save(p *models.Paste) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	const query = `
		INSERT INTO pastes (id, content, created_at, expires_at, one_time)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := s.DB.Exec(ctx, query,
		p.ID,
		p.Content,
		p.CreatedAt,
		p.ExpiresAt,
		p.OneTime,
	)
	if err != nil {
		return fmt.Errorf("insert error: %w", err)
	}
	return nil
}
func (s *Store) Get(id string) (*models.Paste, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	const query = `
		SELECT id, content, created_at, expires_at, one_time
		FROM pastes
		WHERE id = $1
	`
	var p models.Paste

	err := s.DB.QueryRow(ctx, query, id).Scan(
		&p.ID,
		&p.Content,
		&p.CreatedAt,
		&p.ExpiresAt,
		&p.OneTime,
	)
	if err != nil {
		return nil, fmt.Errorf("select error: %w", err)
	}
	return &p, nil
}

func (s *Store) Delete(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	const query = `DELETE FROM pastes WHERE id = $1`
	_, err := s.DB.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete error: %w", err)
	}
	return nil
}
