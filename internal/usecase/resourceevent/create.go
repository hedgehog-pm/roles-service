package resourceevent

import (
	"context"

	"github.com/hedgehog-pm/roles-service/internal/domain"
)

func (usecase *Usecase) create(ctx context.Context, event Event) error {
	if event.Target.Type == domain.ScopeWorkspace {
		if event.WorkspaceID != 0 && event.WorkspaceID != event.Target.ID {
			return domain.ErrConflict
		}

		created, err := usecase.resources.RegisterWorkspace(ctx, event.Target.ID)
		if err != nil || !created {
			return err
		}

		if err := usecase.copyDefaults(ctx, event.Target, event.ActorID); err != nil {
			return err
		}

		return usecase.join(ctx, event, event.Target.ID)
	}

	if err := usecase.resources.LockWorkspace(ctx, event.WorkspaceID); err != nil {
		return err
	}

	created, err := usecase.resources.RegisterProject(ctx, event.Target.ID, event.WorkspaceID)
	if err != nil {
		return err
	}

	if !created {
		_, err := usecase.workspace(ctx, event)
		return err
	}

	return usecase.join(ctx, event, event.WorkspaceID)
}

func (usecase *Usecase) copyDefaults(ctx context.Context, workspace domain.Scope, actorID int) error {
	defaults, err := usecase.templates.Defaults(ctx)
	if err != nil {
		return err
	}

	if len(defaults) != 4 {
		return domain.ErrNotFound
	}

	for _, template := range defaults {
		if template.DefaultFor.ScopeType() != template.Permissions.ScopeType() {
			return domain.NewError(domain.CodeInvalidInput, "invalid default template")
		}

		role, err := domain.NewRole(template.Name, workspace, template.Permissions, actorID)
		if err != nil {
			return err
		}

		role.Kind = template.DefaultFor
		if _, err := usecase.roles.Insert(ctx, role); err != nil {
			return err
		}
	}

	return nil
}
