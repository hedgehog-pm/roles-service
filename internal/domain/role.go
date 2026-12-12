package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

type Role struct {
	ID          int
	Name        string
	Permissions PermissionSet
	DefinedIn   Scope
	Kind        RoleKind
	Version     int64
	CreatedBy   int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewRole(
	name string,
	definedIn Scope,
	permissions PermissionSet,
	createdBy int,
) (*Role, error) {
	name, err := roleName(name)
	if err != nil {
		return nil, err
	}

	if len(permissions.codes) == 0 {
		return nil, FieldError(CodeEmptyPermissions, "permission_codes", "at least one permission is required")
	}

	expected, err := DefinitionScope(permissions.ScopeType(), definedIn.WorkspaceID())
	if err != nil || expected != definedIn {
		return nil, NewError(CodeInvalidInput, "permissions scope does not match role scope")
	}

	if createdBy <= 0 {
		return nil, NewError(CodeInvalidInput, "creator ID must be positive")
	}

	now := time.Now().UTC()

	return &Role{
		Name:        name,
		Permissions: permissions,
		DefinedIn:   definedIn,
		Kind:        CustomRole,
		Version:     1,
		CreatedBy:   createdBy,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

func roleName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 200 {
		return "", FieldError(CodeInvalidInput, "name", "name must contain 1 to 200 Unicode characters")
	}

	return name, nil
}

func (r *Role) Update(name string, permissions PermissionSet) error {
	name, err := roleName(name)
	if err != nil {
		return err
	}

	if permissions.ScopeType() != r.Permissions.ScopeType() {
		return NewError(CodeInvalidInput, "permissions scope does not match role scope")
	}

	if len(permissions.codes) == 0 {
		return FieldError(CodeEmptyPermissions, "permission_codes", "at least one permission is required")
	}

	if name == r.Name && r.Permissions.Equal(permissions) {
		return nil
	}

	r.Name = name
	r.Permissions = permissions
	r.Version++
	r.UpdatedAt = time.Now().UTC()

	return nil
}

func (r *Role) AssignmentTarget(target Scope) (Scope, error) {
	if target == (Scope{}) {
		if r.Permissions.ScopeType() == ScopeProject {
			return Scope{}, FieldError(CodeInvalidInput, "project_id", "a specific project is required")
		}

		target = r.DefinedIn
	}

	if err := target.Validate(); err != nil {
		return Scope{}, err
	}

	if target.Type != r.Permissions.ScopeType() || target.Type != ScopeProject && target != r.DefinedIn {
		return Scope{}, FieldError(CodeInvalidInput, "target_type", "target does not match role")
	}

	return target, nil
}
