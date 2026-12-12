package roletemplate

import (
	"fmt"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	rolesdb "github.com/hedgehog-pm/roles-service/internal/generated/bob/roletemplate"
)

func (repo *Postgres) restore(row rolesdb.GetTemplateRow) (*domain.RoleTemplate, error) {
	scopeType := domain.ScopeType(row.TargetScopeType)

	permissions, err := repo.catalog.NewSet(scopeType, domain.PermissionCodes(row.Codes))
	if err != nil {
		return nil, fmt.Errorf("restore templates permissions: %w", err)
	}

	key := domain.RoleKind(row.DefaultFor.V)
	if key != "" && key.ScopeType() != scopeType {
		return nil, domain.NewError(domain.CodeInvalidInput, "invalid default template kind")
	}

	value, err := domain.NewRoleTemplate(row.Name, scopeType, permissions, row.CreatedBy)
	if err != nil {
		return nil, err
	}

	value.ID, value.DefaultFor, value.Version = row.ID, key, row.Version
	value.CreatedAt, value.UpdatedAt = row.CreatedAt, row.UpdatedAt

	return value, nil
}
