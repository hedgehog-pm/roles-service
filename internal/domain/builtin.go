package domain

type RoleKind string

const (
	CustomRole           RoleKind = "custom"
	WorkspaceParticipant RoleKind = "workspace_participant"
	WorkspaceOwner       RoleKind = "workspace_owner"
	ProjectParticipant   RoleKind = "project_participant"
	ProjectOwner         RoleKind = "project_owner"
)

func (key RoleKind) ScopeType() ScopeType {
	switch key {
	case WorkspaceParticipant, WorkspaceOwner:
		return ScopeWorkspace
	case ProjectParticipant, ProjectOwner:
		return ScopeProject
	case CustomRole:
	}

	return ""
}

func (key RoleKind) Validate(scopeType ScopeType) error {
	if key != CustomRole && (key.ScopeType() == "" || key.ScopeType() != scopeType) {
		return NewError(CodeInvalidInput, "invalid builtin key for permission scope")
	}

	return nil
}
