package outbox

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	outboxdb "github.com/hedgehog-pm/roles-service/internal/generated/bob/outbox"
	"github.com/hedgehog-pm/roles-service/internal/outbox"
	"github.com/hedgehog-pm/roles-service/internal/storage/postgres"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

func (repo *Postgres) Next(ctx context.Context) (int64, []outbox.Message, error) {
	tx := postgres.Executor(ctx, repo.pool)
	head := outboxdb.NextBatch()

	first, err := postgres.QueryOne(ctx, tx, head, head.Scanner)
	if errors.Is(postgres.MapError(err), domain.ErrNotFound) {
		return 0, nil, nil
	}

	if err != nil {
		return 0, nil, err
	}

	query := outboxdb.BatchMessages(first.BatchID)

	rows, err := postgres.QueryAll(ctx, tx, query, query.Scanner)
	if err != nil {
		return 0, nil, err
	}

	messages := make([]outbox.Message, len(rows))
	for i, row := range rows {
		messages[i] = outbox.Message{ID: row.ID, Type: row.EventType, Payload: row.Payload.Val}
	}

	return first.BatchID, messages, nil
}

func (repo *Postgres) MarkDelivered(ctx context.Context, batchID int64, count int) error {
	tx := postgres.Executor(ctx, repo.pool)

	result, err := postgres.QueryExec(ctx, tx, outboxdb.MarkDelivered(batchID))
	if err != nil {
		return err
	}

	if result.RowsAffected() != int64(count) {
		return fmt.Errorf("outbox batch %d: acknowledged %d of %d messages", batchID, result.RowsAffected(), count)
	}

	return nil
}
