package syncrelations

import (
	"context"

	"github.com/hedgehog-pm/roles-service/internal/outbox"
)

type (
	transactor interface {
		InTx(ctx context.Context, fn func(ctx context.Context) error) error
	}
	repository interface {
		Next(ctx context.Context) (int64, []outbox.Message, error)
		MarkDelivered(ctx context.Context, batchID int64, count int) error
	}
	writer interface {
		Write(ctx context.Context, messages []outbox.Message) error
	}
)
