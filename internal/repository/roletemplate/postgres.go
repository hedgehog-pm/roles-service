package roletemplate

import (
	"context"
	"database/sql"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	rolesdb "github.com/hedgehog-pm/roles-service/internal/generated/bob/roletemplate"
	"github.com/hedgehog-pm/roles-service/internal/pagination"
	"github.com/hedgehog-pm/roles-service/internal/storage/postgres"
	"github.com/hedgehog-pm/roles-service/internal/usecase/roletemplate"
)

type Postgres struct {
	pool    *pgxpool.Pool
	catalog domain.PermissionCatalog
}

func NewPostgres(pool *pgxpool.Pool, catalog domain.PermissionCatalog) *Postgres {
	return &Postgres{pool: pool, catalog: catalog}
}

func (repo *Postgres) Get(ctx context.Context, id int) (*domain.RoleTemplate, error) {
	query := rolesdb.GetTemplate(id)

	row, err := postgres.QueryOne(ctx, postgres.Executor(ctx, repo.pool), query, query.Scanner)
	if err != nil {
		return nil, postgres.MapError(err)
	}

	return repo.restore(row)
}

func (repo *Postgres) LockDefaults(ctx context.Context) error {
	query := rolesdb.LockTemplates()
	_, err := postgres.QueryOne(ctx, postgres.Executor(ctx, repo.pool), query, query.Scanner)

	return postgres.MapError(err)
}

func (repo *Postgres) Defaults(ctx context.Context) ([]*domain.RoleTemplate, error) {
	query := rolesdb.ListDefaults()

	rows, err := postgres.QueryAll(ctx, postgres.Executor(ctx, repo.pool), query, query.Scanner)
	if err != nil {
		return nil, postgres.MapError(err)
	}

	values := make([]*domain.RoleTemplate, 0, len(rows))
	for _, row := range rows {
		value, err := repo.restore(row)
		if err != nil {
			return nil, err
		}

		values = append(values, value)
	}

	return values, nil
}

func (repo *Postgres) Insert(ctx context.Context, value *domain.RoleTemplate) (*domain.RoleTemplate, error) {
	tx := postgres.Executor(ctx, repo.pool)
	query := rolesdb.InsertTemplate([]rolesdb.InsertTemplate_Rows{{
		Name: value.Name, TargetScopeType: string(value.TargetScopeType),
		DefaultFor: sql.Null[string]{V: string(value.DefaultFor), Valid: value.DefaultFor != ""},
		Version:    value.Version, CreatedBy: value.CreatedBy, CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt,
	}})

	row, err := postgres.QueryOne(ctx, tx, query, query.Scanner)
	if err != nil {
		return nil, postgres.MapError(err)
	}

	saved := &domain.RoleTemplate{
		ID: row.ID, Name: row.Name, TargetScopeType: domain.ScopeType(row.TargetScopeType), DefaultFor: value.DefaultFor,
		Permissions: value.Permissions, Version: row.Version, CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
	if err := saveTemplatePermissions(ctx, tx, saved); err != nil {
		return nil, postgres.MapError(err)
	}

	if err := templateEvent(ctx, tx, "RoleTemplateCreated", saved); err != nil {
		return nil, err
	}

	return saved, nil
}

func (repo *Postgres) Update(ctx context.Context, value *domain.RoleTemplate, expected int64, previous domain.PermissionSet) error {
	tx := postgres.Executor(ctx, repo.pool)

	affected, err := postgres.QueryExec(ctx, tx, rolesdb.UpdateTemplate(value.Name, value.Version, value.UpdatedAt, value.ID, expected))
	if err != nil {
		return postgres.MapError(err)
	}

	if affected.RowsAffected() != 1 {
		query := rolesdb.GetTemplateForUpdate(value.ID)
		if _, err := postgres.QueryOne(ctx, tx, query, query.Scanner); err != nil {
			return postgres.MapError(err)
		}

		return domain.ErrConflict
	}

	if value.Version == expected {
		return nil
	}

	if !previous.Equal(value.Permissions) {
		if _, err := postgres.QueryExec(ctx, tx, rolesdb.ClearTemplatePermissions(value.ID)); err != nil {
			return postgres.MapError(err)
		}

		if err := saveTemplatePermissions(ctx, tx, value); err != nil {
			return postgres.MapError(err)
		}
	}

	return templateEvent(ctx, tx, "RoleTemplateUpdated", value)
}

func saveTemplatePermissions(ctx context.Context, tx postgres.CommandExecutor, value *domain.RoleTemplate) error {
	codes := value.Permissions.Codes()

	rows := make([]rolesdb.InsertTemplatePermission_Rows, len(codes))
	for i, code := range codes {
		rows[i] = rolesdb.InsertTemplatePermission_Rows{TemplateID: value.ID, PermissionCode: string(code)}
	}

	_, err := postgres.QueryExec(ctx, tx, rolesdb.InsertTemplatePermission(rows))

	return err
}

func (repo *Postgres) GetForUpdate(ctx context.Context, id int) (*domain.RoleTemplate, error) {
	query := rolesdb.GetTemplateForUpdate(id)

	row, err := postgres.QueryOne(ctx, postgres.Executor(ctx, repo.pool), query, query.Scanner)
	if err != nil {
		return nil, postgres.MapError(err)
	}

	return repo.restore(row)
}

func (repo *Postgres) Delete(ctx context.Context, value *domain.RoleTemplate) error {
	tx := postgres.Executor(ctx, repo.pool)

	if _, err := postgres.QueryExec(ctx, tx, rolesdb.DeleteTemplate(value.ID)); err != nil {
		return postgres.MapError(err)
	}

	return templateEvent(ctx, tx, "RoleTemplateDeleted", value)
}

func (repo *Postgres) Page(ctx context.Context, filter roletemplate.Filter, options pagination.Options) (pagination.Page[*domain.RoleTemplate], error) {
	result := pagination.Page[*domain.RoleTemplate]{Items: make([]*domain.RoleTemplate, 0), Limit: options.Limit, Offset: options.Offset}

	tx := postgres.Executor(ctx, repo.pool)
	count := rolesdb.CountTemplates(string(filter.TargetScopeType), options.Search)

	total, err := postgres.QueryOne(ctx, tx, count, count.Scanner)
	if err != nil {
		return result, postgres.MapError(err)
	}

	result.Total = total
	query := rolesdb.PageTemplates(string(filter.TargetScopeType), options.Search, options.Sort, options.Direction, options.Limit, options.Offset)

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
