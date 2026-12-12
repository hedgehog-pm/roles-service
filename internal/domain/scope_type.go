package domain

type ScopeType string

const (
	ScopeSystem    ScopeType = "system"
	ScopeWorkspace ScopeType = "workspace"
	ScopeProject   ScopeType = "project"
)

type Scope struct {
	Type ScopeType
	ID   int
}

func System() Scope {
	return Scope{Type: ScopeSystem, ID: 1}
}

func (scope Scope) Validate() error {
	if err := scope.Type.Validate(); err != nil {
		return err
	}

	if scope.ID <= 0 || scope.Type == ScopeSystem && scope != System() {
		return FieldError(CodeInvalidInput, "target_id", "invalid target ID")
	}

	return nil
}

func (scope Scope) WorkspaceID() int {
	if scope.Type == ScopeWorkspace {
		return scope.ID
	}

	return 0
}

func (scope Scope) ProjectID() int {
	if scope.Type == ScopeProject {
		return scope.ID
	}

	return 0
}

func (s ScopeType) Validate() error {
	switch s {
	case ScopeSystem, ScopeWorkspace, ScopeProject:
		return nil
	default:
		return FieldError(CodeInvalidInput, "scope_type", "unknown scope type")
	}
}

func DefinitionScope(scopeType ScopeType, workspaceID int) (Scope, error) {
	if err := scopeType.Validate(); err != nil {
		return Scope{}, err
	}

	switch {
	case scopeType == ScopeSystem && workspaceID != 0:
		return Scope{}, FieldError(CodeInvalidInput, "workspace_id", "system roles have no workspace")
	case scopeType == ScopeSystem:
		return System(), nil
	case workspaceID <= 0:
		return Scope{}, FieldError(CodeInvalidInput, "workspace_id", "workspace ID is required")
	default:
		return Scope{Type: ScopeWorkspace, ID: workspaceID}, nil
	}
}
