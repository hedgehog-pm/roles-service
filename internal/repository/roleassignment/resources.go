package roleassignment

import (
	"context"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	rolesdb "github.com/hedgehog-pm/roles-service/internal/generated/bob/roleassignment"
	"github.com/hedgehog-pm/roles-service/internal/storage/postgres"
)

func (repo *Postgres) RegisterWorkspace(ctx context.Context, workspaceID int) (bool, error) {
	query := rolesdb.RegisterWorkspace([]rolesdb.RegisterWorkspace_Rows{{ID: []int{workspaceID}}})
	result, err := postgres.QueryExec(ctx, postgres.Executor(ctx, repo.pool), query)

	return result.RowsAffected() == 1, postgres.MapError(err)
}

func (repo *Postgres) RegisterProject(ctx context.Context, projectID, workspaceID int) (bool, error) {
	query := rolesdb.RegisterProject([]rolesdb.RegisterProject_Rows{{ID: projectID, WorkspaceID: workspaceID}})
	result, err := postgres.QueryExec(ctx, postgres.Executor(ctx, repo.pool), query)

	return result.RowsAffected() == 1, postgres.MapError(err)
}

func (repo *Postgres) LockWorkspace(ctx context.Context, workspaceID int) error {
	query := rolesdb.LockWorkspace(workspaceID)
	_, err := postgres.QueryOne(ctx, postgres.Executor(ctx, repo.pool), query, query.Scanner)

	return postgres.MapError(err)
}

func (repo *Postgres) ProjectWorkspace(ctx context.Context, projectID int) (int, error) {
	query := rolesdb.ProjectWorkspace(projectID)
	workspaceID, err := postgres.QueryOne(ctx, postgres.Executor(ctx, repo.pool), query, query.Scanner)

	return workspaceID, postgres.MapError(err)
}

func (repo *Postgres) IsMember(ctx context.Context, userID int, target domain.Scope, key domain.RoleKind) (bool, error) {
	query := rolesdb.IsMember(userID, string(target.Type), target.ID, string(key))
	member, err := postgres.QueryOne(ctx, postgres.Executor(ctx, repo.pool), query, query.Scanner)

	return member, postgres.MapError(err)
}

func (repo *Postgres) RecordEvent(ctx context.Context, eventID, operation string, target domain.Scope, userID, roleID int) (bool, error) {
	tx := postgres.Executor(ctx, repo.pool)
	insert := rolesdb.RecordEvent([]rolesdb.RecordEvent_Rows{{
		EventID: eventID, Operation: operation, TargetType: string(target.Type), TargetID: target.ID, UserID: userID, RoleID: roleID,
	}})

	result, err := postgres.QueryExec(ctx, tx, insert)
	if err != nil {
		return false, postgres.MapError(err)
	}

	if result.RowsAffected() == 1 {
		return true, nil
	}

	query := rolesdb.GetEvent(eventID)

	previous, err := postgres.QueryOne(ctx, tx, query, query.Scanner)
	if err != nil {
		return false, postgres.MapError(err)
	}

	if previous.Operation != operation || previous.UserID != userID || previous.RoleID != roleID ||
		previous.TargetID != target.ID || previous.TargetType != string(target.Type) {
		return false, domain.ErrConflict
	}

	return false, nil
}
