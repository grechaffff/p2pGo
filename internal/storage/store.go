package storage

import (
	"context"

	"p2p-registry/internal/model"
)


type Store interface {
	UpsertNode(ctx context.Context, req model.RegisterRequest) error
	GetNodesByUser(ctx context.Context, userID string) ([]model.Node, error)
	Close()
}
