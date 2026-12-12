package resourceevent

import (
	"context"

	"github.com/hedgehog-pm/roles-service/internal/domain"
)

func (usecase *Usecase) join(ctx context.Context, event Event, workspaceID int) error {
	workspace := domain.Scope{Type: domain.ScopeWorkspace, ID: workspaceID}
	if err := usecase.grant(ctx, event, workspace, domain.WorkspaceParticipant); err != nil {
		return err
	}

	owner := domain.WorkspaceOwner

	if event.Target.Type == domain.ScopeProject {
		if err := usecase.grant(ctx, event, workspace, domain.ProjectParticipant); err != nil {
			return err
		}

		owner = domain.ProjectOwner
	}

	if event.Operation == Create {
		return usecase.grant(ctx, event, workspace, owner)
	}

	if event.RoleID != 0 {
		_, err := usecase.assign.Do(ctx, event.ActorID, event.RoleID, event.UserID, event.Target)
		return err
	}

	return nil
}

func (usecase *Usecase) grant(ctx context.Context, event Event, workspace domain.Scope, key domain.RoleKind) error {
	role, err := usecase.roles.Builtin(ctx, workspace.ID, key)
	if err != nil {
		return err
	}

	target := workspace
	if key.ScopeType() == domain.ScopeProject {
		target = event.Target
	}

	assignment, err := domain.NewRoleAssignment(role.ID, event.UserID, event.ActorID, target)
	if err != nil {
		return err
	}

	_, err = usecase.assignments.Ensure(ctx, assignment, role)

	return err
}
