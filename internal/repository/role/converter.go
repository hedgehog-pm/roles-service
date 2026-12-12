package role

import (
	"fmt"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	rolesdb "github.com/hedgehog-pm/roles-service/internal/generated/bob/role"
)

func (repo *Postgres) restore(row rolesdb.GetRoleRow) (*domain.Role, error) {
	scopeType := domain.ScopeType(row.ScopeType)

	permissions, err := repo.catalog.NewSet(scopeType, domain.PermissionCodes(row.Codes))
	if err != nil {
		return nil, fmt.Errorf("restore roles permissions: %w", err)
	}

	definedIn, err := domain.DefinitionScope(scopeType, row.WorkspaceID.V)
	if err != nil {
		return nil, err
	}

	key := domain.RoleKind(row.Kind)
	if err := key.Validate(scopeType); err != nil {
		return nil, err
	}

	value, err := domain.NewRole(row.Name, definedIn, permissions, row.CreatedBy)
	if err != nil {
		return nil, err
	}

	value.ID, value.Kind, value.Version = row.ID, key, row.Version
	value.CreatedAt, value.UpdatedAt = row.CreatedAt, row.UpdatedAt

	return value, nil
}
