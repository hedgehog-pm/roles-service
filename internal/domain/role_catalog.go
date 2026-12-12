package domain

type RoleCatalog struct {
	scopeType   ScopeType
	workspaceID int
}

func SystemRoles() RoleCatalog {
	return RoleCatalog{scopeType: ScopeSystem}
}

func WorkspaceRoles(workspaceID int) RoleCatalog {
	return RoleCatalog{scopeType: ScopeWorkspace, workspaceID: workspaceID}
}

func ProjectRoles(workspaceID int) RoleCatalog {
	return RoleCatalog{scopeType: ScopeProject, workspaceID: workspaceID}
}

func (catalog RoleCatalog) ScopeType() ScopeType {
	return catalog.scopeType
}

func (catalog RoleCatalog) DefinedIn() (Scope, error) {
	return DefinitionScope(catalog.scopeType, catalog.workspaceID)
}

func (catalog RoleCatalog) Contains(role *Role) bool {
	definedIn, err := catalog.DefinedIn()

	return err == nil && role.DefinedIn == definedIn && role.Permissions.ScopeType() == catalog.scopeType
}

func (catalog RoleCatalog) NewRole(name string, permissions PermissionSet, createdBy int) (*Role, error) {
	definedIn, err := catalog.DefinedIn()
	if err != nil {
		return nil, err
	}

	if permissions.ScopeType() != catalog.scopeType {
		return nil, NewError(CodePermissionScope, "permissions do not match role catalog")
	}

	return NewRole(name, definedIn, permissions, createdBy)
}
