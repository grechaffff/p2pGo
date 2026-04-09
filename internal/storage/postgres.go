package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"

	"p2p-registry/internal/model"
)


type Storage struct {
	db *sql.DB
}


func New(ctx context.Context, databaseURL string) (*Storage, error) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("sql.Open: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping: %w", err)
	}

	s := &Storage{db: db}
	if err := s.migrate(ctx); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}


func (s *Storage) Close() {
	s.db.Close()
}

// migrate создаёт таблицу, если её нет.
func (s *Storage) migrate(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS p2p_nodes (
		id         BIGSERIAL PRIMARY KEY,
		user_id    TEXT NOT NULL,
		device_id  TEXT NOT NULL,
		public_key TEXT NOT NULL,
		updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
		UNIQUE (user_id, device_id)
	);`
	_, err := s.db.ExecContext(ctx, query)
	return err
}


func (s *Storage) UpsertNode(ctx context.Context, req model.RegisterRequest) error {
	query := `
	INSERT INTO p2p_nodes (user_id, device_id, public_key, updated_at)
	VALUES ($1, $2, $3, now())
	ON CONFLICT (user_id, device_id)
	DO UPDATE SET public_key = EXCLUDED.public_key, updated_at = now();`

	_, err := s.db.ExecContext(ctx, query, req.UserID, req.DeviceID, req.PublicKey)
	return err
}

// GetNodesByUser возвращает все узлы пользователя.
func (s *Storage) GetNodesByUser(ctx context.Context, userID string) ([]model.Node, error) {
	query := `
	SELECT device_id, public_key, updated_at
	FROM p2p_nodes
	WHERE user_id = $1
	ORDER BY updated_at DESC;`

	rows, err := s.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodes []model.Node
	for rows.Next() {
		var n model.Node
		var t time.Time
		if err := rows.Scan(&n.DeviceID, &n.PublicKey, &t); err != nil {
			return nil, err
		}
		n.UpdatedAt = t.UTC()
		nodes = append(nodes, n)
	}
	return nodes, rows.Err()
}
