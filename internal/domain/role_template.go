package domain

import "time"

type RoleTemplate struct {
	ID              int
	DefaultFor      RoleKind
	Name            string
	TargetScopeType ScopeType
	Permissions     PermissionSet
	Version         int64
	CreatedBy       int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func NewRoleTemplate(
	name string,
	targetScopeType ScopeType,
	permissions PermissionSet,
	createdBy int,
) (*RoleTemplate, error) {
	name, err := roleName(name)
	if err != nil {
		return nil, err
	}

	switch targetScopeType {
	case ScopeSystem, ScopeWorkspace, ScopeProject:
	default:
		return nil, NewError(CodeInvalidInput, "unknown target scope type")
	}

	if permissions.ScopeType() != targetScopeType {
		return nil, NewError(CodeInvalidInput,
			"permissions scope does not match template target scope",
		)
	}

	if len(permissions.codes) == 0 {
		return nil, FieldError(CodeEmptyPermissions, "permission_codes", "at least one permission is required")
	}

	if createdBy <= 0 {
		return nil, NewError(CodeInvalidInput, "creator ID must be positive")
	}

	now := time.Now().UTC()

	return &RoleTemplate{
		Name:            name,
		TargetScopeType: targetScopeType,
		Permissions:     permissions,
		Version:         1,
		CreatedBy:       createdBy,
		CreatedAt:       now,
		UpdatedAt:       now,
	}, nil
}

func (t *RoleTemplate) Update(name string, permissions PermissionSet) error {
	name, err := roleName(name)
	if err != nil {
		return err
	}

	if permissions.ScopeType() != t.TargetScopeType {
		return NewError(CodeInvalidInput,
			"permissions scope does not match template target scope",
		)
	}

	if len(permissions.codes) == 0 {
		return FieldError(CodeEmptyPermissions, "permission_codes", "at least one permission is required")
	}

	if name == t.Name && t.Permissions.Equal(permissions) {
		return nil
	}

	t.Name = name
	t.Permissions = permissions
	t.Version++
	t.UpdatedAt = time.Now().UTC()

	return nil
}
