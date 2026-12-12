package syncrelations

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

type Usecase struct {
	repo   repository
	tx     transactor
	writer writer
}

func New(repo repository, tx transactor, writer writer) *Usecase {
	return &Usecase{repo: repo, tx: tx, writer: writer}
}

func (usecase *Usecase) Do(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	var processed bool

	err := usecase.tx.InTx(ctx, func(ctx context.Context) error {
		batchID, messages, err := usecase.repo.Next(ctx)
		if err != nil {
			return fmt.Errorf("fetch outbox: %w", err)
		}

		if len(messages) == 0 {
			return nil
		}

		if err := usecase.writer.Write(ctx, messages); err != nil {
			return fmt.Errorf("deliver batch %d: %w", batchID, err)
		}

		if err := usecase.repo.MarkDelivered(ctx, batchID, len(messages)); err != nil {
			return fmt.Errorf("acknowledge batch %d: %w", batchID, err)
		}

		processed = true

		return nil
	})

	return processed && err == nil, err
}

func (usecase *Usecase) Run(ctx context.Context) {
	backoff := time.Second

	for ctx.Err() == nil {
		processed, err := usecase.Do(ctx)
		if ctx.Err() != nil {
			return
		}

		delay := 500 * time.Millisecond

		if err != nil {
			slog.ErrorContext(ctx, "SpiceDB sync failed", "error", err, "retry_in", backoff)
			delay = backoff
			backoff = min(2*backoff, 30*time.Second)
		} else {
			backoff = time.Second
		}

		if processed {
			continue
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}
