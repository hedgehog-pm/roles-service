package integration_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hedgehog-pm/roles-service/internal/api"
	"github.com/hedgehog-pm/roles-service/internal/domain"
	rolerepo "github.com/hedgehog-pm/roles-service/internal/repository/role"
	assignmentrepo "github.com/hedgehog-pm/roles-service/internal/repository/roleassignment"
	templaterepo "github.com/hedgehog-pm/roles-service/internal/repository/roletemplate"
	"github.com/hedgehog-pm/roles-service/internal/storage/postgres"
	"github.com/hedgehog-pm/roles-service/internal/usecase/assignmenttarget"
	"github.com/hedgehog-pm/roles-service/internal/usecase/assignrole"
	"github.com/hedgehog-pm/roles-service/internal/usecase/createrole"
	"github.com/hedgehog-pm/roles-service/internal/usecase/createtemplate"
	"github.com/hedgehog-pm/roles-service/internal/usecase/initsystem"
	"github.com/hedgehog-pm/roles-service/internal/usecase/listroleassignments"
	"github.com/hedgehog-pm/roles-service/internal/usecase/listroles"
	"github.com/hedgehog-pm/roles-service/internal/usecase/permission"
	"github.com/hedgehog-pm/roles-service/internal/usecase/resourceevent"
	"github.com/hedgehog-pm/roles-service/internal/usecase/role"
	"github.com/hedgehog-pm/roles-service/internal/usecase/roleassignment"
	"github.com/hedgehog-pm/roles-service/internal/usecase/roletemplate"
	"github.com/hedgehog-pm/roles-service/internal/usecase/updaterole"
	"github.com/hedgehog-pm/roles-service/internal/usecase/updatetemplate"
)

type fixture struct {
	db     *pgxpool.Pool
	server http.Handler
	init   *initsystem.Usecase
	events *resourceevent.Usecase
	roles  *rolerepo.Postgres
	assign *assignrole.Usecase
}

func setup(t *testing.T) *fixture {
	t.Helper()

	db, migrations := database(t, "")
	if _, err := migrations.Up(t.Context()); err != nil {
		t.Fatal(err)
	}

	return newFixture(t, db)
}

func newFixture(t *testing.T, db *pgxpool.Pool) *fixture {
	t.Helper()

	catalog, err := domain.NewPermissionCatalog()
	if err != nil {
		t.Fatal(err)
	}

	tx := postgres.NewTransactor(db)
	roles := rolerepo.NewPostgres(db, catalog)
	templates := templaterepo.NewPostgres(db, catalog)
	assignments := assignmentrepo.NewPostgres(db)
	targets := assignmenttarget.New(roles, assignments)
	assign := assignrole.New(assignments, tx, targets)
	permissions := permission.New(catalog)

	server, err := api.NewServer(
		api.NewRoleHandler(
			role.New(roles, tx),
			listroles.New(roles, tx, catalog),
			createrole.New(roles, tx, catalog),
			updaterole.New(roles, tx, catalog),
			permissions,
		),
		api.NewRoleTemplateHandler(
			roletemplate.New(templates, tx),
			createtemplate.New(templates, tx, catalog),
			updatetemplate.New(templates, tx, catalog),
			permissions,
		),
		api.NewRoleAssignmentHandler(
			assign,
			roleassignment.New(assignments, tx, targets),
			listroleassignments.New(assignments, tx, targets),
		),
		api.NewPermissionHandler(permissions),
	)
	if err != nil {
		t.Fatal(err)
	}

	server.Use(api.DevelopmentActor())

	return &fixture{
		db: db, server: server, roles: roles, assign: assign, init: initsystem.New(templates, tx, catalog),
		events: resourceevent.New(tx, templates, roles, assignments, assignments, assign),
	}
}

func (f *fixture) initialize(t *testing.T) {
	t.Helper()

	if err := f.init.Do(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
}

func workspace(id int) domain.Scope { return domain.Scope{Type: domain.ScopeWorkspace, ID: id} }
func project(id int) domain.Scope   { return domain.Scope{Type: domain.ScopeProject, ID: id} }

func (f *fixture) apply(t *testing.T, events ...resourceevent.Event) {
	t.Helper()

	for _, event := range events {
		if err := f.events.Do(t.Context(), event); err != nil {
			t.Fatalf("event %+v: %v", event, err)
		}
	}
}

func create(target domain.Scope, parent, user int) resourceevent.Event {
	return resourceevent.Event{Operation: resourceevent.Create, Target: target, WorkspaceID: parent, UserID: user, ActorID: user}
}

func join(id string, target domain.Scope, user, extra int) resourceevent.Event {
	return resourceevent.Event{ID: id, Operation: resourceevent.Join, Target: target, UserID: user, ActorID: 1, RoleID: extra}
}

func leave(id string, target domain.Scope, user int) resourceevent.Event {
	return resourceevent.Event{ID: id, Operation: resourceevent.Leave, Target: target, UserID: user, ActorID: 1}
}

func (f *fixture) request(t *testing.T, method, path, body string, want int) []byte {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, path, bytes.NewBufferString(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	rec := httptest.NewRecorder()
	f.server.ServeHTTP(rec, req)

	if rec.Code != want || want == http.StatusNoContent && rec.Body.Len() != 0 {
		t.Fatalf("%s %s: got %d %s, want %d", method, path, rec.Code, rec.Body.String(), want)
	}

	return rec.Body.Bytes()
}

func decode[T any](t *testing.T, body []byte) T {
	t.Helper()

	var result T
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}

	return result
}
