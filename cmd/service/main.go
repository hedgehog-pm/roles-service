package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hedgehog-pm/roles-service/internal/api"
	"github.com/hedgehog-pm/roles-service/internal/domain"
	rolerepository "github.com/hedgehog-pm/roles-service/internal/repository/role"
	assignmentrepository "github.com/hedgehog-pm/roles-service/internal/repository/roleassignment"
	templaterepository "github.com/hedgehog-pm/roles-service/internal/repository/roletemplate"
	"github.com/hedgehog-pm/roles-service/internal/storage/postgres"
	"github.com/hedgehog-pm/roles-service/internal/usecase/assignmenttarget"
	"github.com/hedgehog-pm/roles-service/internal/usecase/assignrole"
	"github.com/hedgehog-pm/roles-service/internal/usecase/createrole"
	"github.com/hedgehog-pm/roles-service/internal/usecase/createtemplate"
	"github.com/hedgehog-pm/roles-service/internal/usecase/initsystem"
	"github.com/hedgehog-pm/roles-service/internal/usecase/listroleassignments"
	"github.com/hedgehog-pm/roles-service/internal/usecase/listroles"
	"github.com/hedgehog-pm/roles-service/internal/usecase/permission"
	"github.com/hedgehog-pm/roles-service/internal/usecase/role"
	"github.com/hedgehog-pm/roles-service/internal/usecase/roleassignment"
	"github.com/hedgehog-pm/roles-service/internal/usecase/roletemplate"
	"github.com/hedgehog-pm/roles-service/internal/usecase/updaterole"
	"github.com/hedgehog-pm/roles-service/internal/usecase/updatetemplate"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		slog.ErrorContext(ctx, "service failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is not set")
	}

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return errors.New("invalid PostgreSQL configuration")
	}

	startup, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	db, err := pgxpool.NewWithConfig(startup, config)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	if err := db.Ping(startup); err != nil {
		return fmt.Errorf("connect database: %w", err)
	}

	catalog, err := domain.NewPermissionCatalog()
	if err != nil {
		return fmt.Errorf("create permission catalog: %w", err)
	}

	transactor := postgres.NewTransactor(db)
	roles := rolerepository.NewPostgres(db, catalog)
	templates := templaterepository.NewPostgres(db, catalog)
	assignments := assignmentrepository.NewPostgres(db)

	if err := initsystem.New(templates, transactor, catalog).Do(startup, 1); err != nil {
		return fmt.Errorf("initialize system templates: %w", err)
	}

	permissions := permission.New(catalog)
	roleHandler := api.NewRoleHandler(
		role.New(roles, transactor),
		listroles.New(roles, transactor, catalog),
		createrole.New(roles, transactor, catalog),
		updaterole.New(roles, transactor, catalog),
		permissions,
	)
	templateHandler := api.NewRoleTemplateHandler(
		roletemplate.New(templates, transactor),
		createtemplate.New(templates, transactor, catalog),
		updatetemplate.New(templates, transactor, catalog),
		permissions,
	)

	targets := assignmenttarget.New(roles, assignments)
	assignmentHandler := api.NewRoleAssignmentHandler(
		assignrole.New(assignments, transactor, targets),
		roleassignment.New(assignments, transactor, targets),
		listroleassignments.New(assignments, transactor, targets),
	)

	server, err := api.NewServer(
		roleHandler,
		templateHandler,
		assignmentHandler,
		api.NewPermissionHandler(permissions),
	)
	if err != nil {
		return err
	}

	server.Use(api.DevelopmentActor())
	slog.WarnContext(ctx, "development authentication bypass enabled", "actor_id", 1)

	stopSync, err := startSync(ctx, db, transactor)
	if err != nil {
		return err
	}
	defer stopSync()

	return serve(ctx, newHTTPServer(server))
}

func newHTTPServer(handler http.Handler) *http.Server {
	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		address = ":8080"
	}

	return &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func serve(ctx context.Context, server *http.Server) error {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", server.Addr)
	if err != nil {
		return fmt.Errorf("listen http: %w", err)
	}
	defer func() { _ = server.Close() }()

	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(listener) }()

	slog.InfoContext(ctx, "http server started", "address", listener.Addr().String())

	select {
	case <-ctx.Done():
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve http: %w", err)
		}

		return nil
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown http server: %w", err)
	}

	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve http: %w", err)
	}

	return nil
}
