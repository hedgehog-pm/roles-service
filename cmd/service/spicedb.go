package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"sync"

	authzed "github.com/authzed/authzed-go/v1"
	"github.com/authzed/grpcutil"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	outboxrepo "github.com/hedgehog-pm/roles-service/internal/repository/outbox"
	"github.com/hedgehog-pm/roles-service/internal/spicedb"
	"github.com/hedgehog-pm/roles-service/internal/storage/postgres"
	"github.com/hedgehog-pm/roles-service/internal/usecase/syncrelations"
)

func startSync(ctx context.Context, db *pgxpool.Pool, tx *postgres.Transactor) (func(), error) {
	endpoint, token := os.Getenv("SPICEDB_ENDPOINT"), os.Getenv("SPICEDB_TOKEN")
	if endpoint == "" && token == "" {
		slog.InfoContext(ctx, "SpiceDB sync disabled")
		return func() {}, nil
	}

	if endpoint == "" || token == "" {
		return nil, errors.New("SPICEDB_ENDPOINT and SPICEDB_TOKEN must be set together")
	}

	client, err := newClient(endpoint, token, os.Getenv("SPICEDB_INSECURE"))
	if err != nil {
		return nil, fmt.Errorf("configure SpiceDB: %w", err)
	}

	worker := syncrelations.New(outboxrepo.NewPostgres(db), tx, spicedb.NewWriter(client))
	ctx, cancel := context.WithCancel(ctx)

	var group sync.WaitGroup
	group.Go(func() { worker.Run(ctx) })

	return func() {
		cancel()
		group.Wait()

		if err := client.Close(); err != nil {
			slog.ErrorContext(ctx, "close SpiceDB client", "error", err)
		}
	}, nil
}

func newClient(endpoint, token, plaintext string) (*authzed.Client, error) {
	if plaintext != "" {
		enabled, err := strconv.ParseBool(plaintext)
		if err != nil {
			return nil, fmt.Errorf("parse SPICEDB_INSECURE: %w", err)
		}

		if enabled {
			return authzed.NewClient(endpoint, grpc.WithTransportCredentials(insecure.NewCredentials()), grpcutil.WithInsecureBearerToken(token))
		}
	}

	certs, err := grpcutil.WithSystemCerts(grpcutil.VerifyCA)
	if err != nil {
		return nil, err
	}

	return authzed.NewClient(endpoint, certs, grpcutil.WithBearerToken(token))
}
