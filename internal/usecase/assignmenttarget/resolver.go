package assignmenttarget

import (
	"context"

	"github.com/hedgehog-pm/roles-service/internal/domain"
)

type Resolver struct {
	roles     roleReader
	resources resources
}

func New(roles roleReader, resources resources) Resolver {
	return Resolver{roles: roles, resources: resources}
}

func (resolver Resolver) Resolve(ctx context.Context, roleID int, target domain.Scope) (*domain.Role, domain.Scope, error) {
	return resolver.resolve(ctx, roleID, target, false)
}

func (resolver Resolver) resolve(ctx context.Context, roleID int, target domain.Scope, forUpdate bool) (*domain.Role, domain.Scope, error) {
	read := resolver.roles.Get
	if forUpdate {
		read = resolver.roles.GetForUpdate
	}

	role, err := read(ctx, roleID)
	if err != nil {
		return nil, domain.Scope{}, err
	}

	target, err = role.AssignmentTarget(target)
	if err != nil {
		return nil, domain.Scope{}, err
	}

	if target.Type == domain.ScopeProject {
		parent, err := resolver.resources.ProjectWorkspace(ctx, target.ID)
		if err != nil {
			return nil, domain.Scope{}, err
		}

		if parent != role.DefinedIn.ID {
			return nil, domain.Scope{}, domain.FieldError(domain.CodeInvalidInput, "project_id", "project must belong to the role workspace")
		}
	}

	return role, target, nil
}

func (resolver Resolver) Manual(ctx context.Context, roleID int, target domain.Scope) (*domain.Role, domain.Scope, error) {
	lockRole := target.Type == domain.ScopeSystem || target == (domain.Scope{})

	role, resolved, err := resolver.resolve(ctx, roleID, target, lockRole)
	if err != nil {
		return nil, domain.Scope{}, err
	}

	if role.Kind != domain.CustomRole {
		return nil, domain.Scope{}, domain.ErrProtected
	}

	if role.DefinedIn.Type == domain.ScopeWorkspace {
		if err := resolver.resources.LockWorkspace(ctx, role.DefinedIn.ID); err != nil {
			return nil, domain.Scope{}, err
		}
	}

	return role, resolved, nil
}
