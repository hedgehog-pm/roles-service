package role

import (
	"context"
	"database/sql"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	rolesdb "github.com/hedgehog-pm/roles-service/internal/generated/bob/role"
	"github.com/hedgehog-pm/roles-service/internal/outbox"
	"github.com/hedgehog-pm/roles-service/internal/pagination"
	"github.com/hedgehog-pm/roles-service/internal/storage/postgres"
	"github.com/hedgehog-pm/roles-service/internal/usecase/listroles"
)

type Postgres struct {
	pool    *pgxpool.Pool
	catalog domain.PermissionCatalog
}

func NewPostgres(pool *pgxpool.Pool, catalog domain.PermissionCatalog) *Postgres {
	return &Postgres{pool: pool, catalog: catalog}
}

func (repo *Postgres) Get(ctx context.Context, id int) (*domain.Role, error) {
	query := rolesdb.GetRole(id)

	row, err := postgres.QueryOne(ctx, postgres.Executor(ctx, repo.pool), query, query.Scanner)
	if err != nil {
		return nil, postgres.MapError(err)
	}

	return repo.restore(row)
}

func (repo *Postgres) Builtin(ctx context.Context, workspaceID int, key domain.RoleKind) (*domain.Role, error) {
	query := rolesdb.GetBuiltin(workspaceID, string(key))

	row, err := postgres.QueryOne(ctx, postgres.Executor(ctx, repo.pool), query, query.Scanner)
	if err != nil {
		return nil, postgres.MapError(err)
	}

	return repo.restore(row)
}

func (repo *Postgres) Insert(ctx context.Context, value *domain.Role) (*domain.Role, error) {
	tx := postgres.Executor(ctx, repo.pool)
	workspaceID := value.DefinedIn.WorkspaceID()
	query := rolesdb.InsertRole([]rolesdb.InsertRole_Rows{{
		Name: value.Name, ScopeType: string(value.Permissions.ScopeType()),
		WorkspaceID: sql.Null[int]{V: workspaceID, Valid: workspaceID != 0},
		Kind:        string(value.Kind),
		Version:     value.Version, CreatedBy: value.CreatedBy, CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt,
	}})

	row, err := postgres.QueryOne(ctx, tx, query, query.Scanner)
	if err != nil {
		return nil, postgres.MapError(err)
	}

	saved := &domain.Role{
		ID: row.ID, Name: row.Name, DefinedIn: value.DefinedIn, Kind: value.Kind,
		Permissions: value.Permissions, Version: row.Version, CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
	if err := saveRolePermissions(ctx, tx, saved); err != nil {
		return nil, postgres.MapError(err)
	}

	if err := roleEvent(ctx, tx, outbox.RoleCreated, rolePayload(saved)); err != nil {
		return nil, postgres.MapError(err)
	}

	return saved, nil
}

func (repo *Postgres) Update(ctx context.Context, value *domain.Role, expected int64, previous domain.PermissionSet) error {
	tx := postgres.Executor(ctx, repo.pool)

	affected, err := postgres.QueryExec(ctx, tx, rolesdb.UpdateRole(value.Name, value.Version, value.UpdatedAt, value.ID, expected))
	if err != nil {
		return postgres.MapError(err)
	}

	if affected.RowsAffected() != 1 {
		query := rolesdb.GetRoleForUpdate(value.ID)
		if _, err := postgres.QueryOne(ctx, tx, query, query.Scanner); err != nil {
			return postgres.MapError(err)
		}

		return domain.ErrConflict
	}

	if value.Version == expected {
		return nil
	}

	if !previous.Equal(value.Permissions) {
		if _, err := postgres.QueryExec(ctx, tx, rolesdb.ClearRolePermissions(value.ID)); err != nil {
			return postgres.MapError(err)
		}

		if err := saveRolePermissions(ctx, tx, value); err != nil {
			return postgres.MapError(err)
		}
	}

	payload := rolePayload(value)
	payload.PreviousCodes = previous.Codes()

	return postgres.MapError(roleEvent(ctx, tx, outbox.RoleUpdated, payload))
}

func saveRolePermissions(ctx context.Context, tx postgres.CommandExecutor, value *domain.Role) error {
	codes := value.Permissions.Codes()

	rows := make([]rolesdb.InsertRolePermission_Rows, len(codes))
	for i, code := range codes {
		rows[i] = rolesdb.InsertRolePermission_Rows{RoleID: value.ID, PermissionCode: string(code)}
	}

	_, err := postgres.QueryExec(ctx, tx, rolesdb.InsertRolePermission(rows))

	return err
}

func (repo *Postgres) GetForUpdate(ctx context.Context, id int) (*domain.Role, error) {
	query := rolesdb.GetRoleForUpdate(id)

	row, err := postgres.QueryOne(ctx, postgres.Executor(ctx, repo.pool), query, query.Scanner)
	if err != nil {
		return nil, postgres.MapError(err)
	}

	return repo.restore(row)
}

func (repo *Postgres) Delete(ctx context.Context, value *domain.Role) error {
	tx := postgres.Executor(ctx, repo.pool)
	id := value.ID

	assignments := rolesdb.RoleAssignmentsForDeletion(id)

	recipients, err := postgres.QueryAll(ctx, tx, assignments, assignments.Scanner)
	if err != nil {
		return postgres.MapError(err)
	}

	payload := rolePayload(value)

	for _, recipient := range recipients {
		payload.Assignments = append(payload.Assignments, outbox.Recipient{TargetID: recipient.TargetID, UserID: recipient.UserID})
	}

	if _, err := postgres.QueryExec(ctx, tx, rolesdb.DeleteRole(id)); err != nil {
		return postgres.MapError(err)
	}

	return postgres.MapError(roleEvent(ctx, tx, outbox.RoleDeleted, payload))
}

func (repo *Postgres) Page(ctx context.Context, scopeType domain.ScopeType, workspaceID int, options listroles.Params) (pagination.Page[*domain.Role], error) {
	result := pagination.Page[*domain.Role]{Items: make([]*domain.Role, 0), Limit: options.Limit, Offset: options.Offset}

	tx := postgres.Executor(ctx, repo.pool)
	count := rolesdb.CountRoles(string(scopeType), workspaceID, options.Search, string(options.PermissionCode))

	total, err := postgres.QueryOne(ctx, tx, count, count.Scanner)
	if err != nil {
		return result, postgres.MapError(err)
	}

	result.Total = total
	query := rolesdb.PageRoles(string(scopeType), workspaceID, options.Search, string(options.PermissionCode), options.Sort, options.Direction, options.Limit, options.Offset)

	rows, err := postgres.QueryAll(ctx, tx, query, query.Scanner)
	if err != nil {
		return result, postgres.MapError(err)
	}

	for _, row := range rows {
		value, err := repo.restore(row)
		if err != nil {
			return result, postgres.MapError(err)
		}

		result.Items = append(result.Items, value)
	}

	return result, nil
}
