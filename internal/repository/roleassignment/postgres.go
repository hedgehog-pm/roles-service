package roleassignment

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	rolesdb "github.com/hedgehog-pm/roles-service/internal/generated/bob/roleassignment"
	"github.com/hedgehog-pm/roles-service/internal/outbox"
	"github.com/hedgehog-pm/roles-service/internal/storage/postgres"
	"github.com/hedgehog-pm/roles-service/internal/usecase/assignrole"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

func (repo *Postgres) Ensure(ctx context.Context, assignment domain.RoleAssignment, role *domain.Role) (assignrole.Result, error) {
	tx := postgres.Executor(ctx, repo.pool)
	target := assignment.Target()
	roleID, userID := assignment.RoleID(), assignment.UserID()

	written, err := postgres.QueryExec(ctx, tx, rolesdb.InsertAssignment([]rolesdb.InsertAssignment_Rows{{
		RoleID: roleID, UserID: userID, TargetType: string(target.Type), TargetID: target.ID,
		AssignedBy: assignment.AssignedBy(), AssignedAt: assignment.AssignedAt(),
	}}))
	if err != nil {
		return assignrole.Result{}, postgres.MapError(err)
	}

	query := rolesdb.GetAssignment(roleID, userID, string(target.Type), target.ID)

	row, err := postgres.QueryOne(ctx, tx, query, query.Scanner)
	if err != nil {
		return assignrole.Result{}, postgres.MapError(err)
	}

	saved, err := domain.RestoreRoleAssignment(row.RoleID, row.UserID, row.AssignedBy, target, row.AssignedAt)
	if err != nil {
		return assignrole.Result{}, err
	}

	created := written.RowsAffected() == 1
	if created {
		payload := assignmentPayload(roleID, userID, target)
		payload.Kind = role.Kind
		payload.WorkspaceID = role.DefinedIn.WorkspaceID()

		if err := event(ctx, tx, outbox.RoleAssigned, roleID, payload); err != nil {
			return assignrole.Result{}, err
		}
	}

	return assignrole.Result{Assignment: saved, Created: created}, nil
}

func (repo *Postgres) Revoke(ctx context.Context, roleID, userID int, target domain.Scope) error {
	if roleID <= 0 {
		return domain.FieldError(domain.CodeInvalidInput, "role_id", "role ID must be positive")
	}

	return repo.deleteAssignments(ctx, userID, roleID, target)
}

func (repo *Postgres) RemoveMember(ctx context.Context, userID int, target domain.Scope) error {
	return repo.deleteAssignments(ctx, userID, 0, target)
}

func (repo *Postgres) deleteAssignments(ctx context.Context, userID, roleID int, target domain.Scope) error {
	tx := postgres.Executor(ctx, repo.pool)
	query := rolesdb.DeleteAssignments(userID, roleID, string(target.Type), target.ID)

	removed, err := postgres.QueryAll(ctx, tx, query, query.Scanner)
	if err != nil {
		return postgres.MapError(err)
	}

	for _, row := range removed {
		removedFrom := domain.Scope{Type: domain.ScopeType(row.TargetType), ID: row.TargetID}

		if err := event(ctx, tx, outbox.RoleRevoked, row.RoleID, assignmentPayload(row.RoleID, userID, removedFrom)); err != nil {
			return err
		}

		if !row.DeleteProjectAssignment {
			continue
		}

		payload := outbox.ProjectRoleAssignment{RoleID: row.RoleID, ProjectID: row.TargetID, Kind: domain.RoleKind(row.Kind)}
		if err := event(ctx, tx, outbox.ProjectRoleAssignmentDeleted, row.RoleID, payload); err != nil {
			return err
		}
	}

	return nil
}
