package initsystem

import "github.com/hedgehog-pm/roles-service/internal/domain"

type preset struct {
	key   domain.RoleKind
	name  string
	codes []domain.PermissionCode
}

func proposedDefaults() []preset {
	return []preset{
		{key: domain.WorkspaceParticipant, name: "Участник РП", codes: []domain.PermissionCode{
			domain.WorkspaceView, domain.WorkspaceParticipantView,
		}},
		{key: domain.WorkspaceOwner, name: "Владелец РП", codes: []domain.PermissionCode{
			domain.WorkspaceEdit, domain.WorkspaceProjectCreate, domain.WorkspaceInvitationCreate,
			domain.WorkspaceParticipantAdd, domain.WorkspaceParticipantRemove,
			domain.WorkspaceRoleView, domain.WorkspaceRoleCreate, domain.WorkspaceRoleEdit,
			domain.WorkspaceRoleDelete, domain.WorkspaceRoleAssign, domain.WorkspaceRoleUnassign,
		}},
		{key: domain.ProjectParticipant, name: "Участник проекта", codes: []domain.PermissionCode{
			domain.ProjectView, domain.ProjectParticipantView, domain.ProjectIssueView,
		}},
		{key: domain.ProjectOwner, name: "Владелец проекта", codes: []domain.PermissionCode{
			domain.ProjectInvitationCreate, domain.ProjectParticipantAdd, domain.ProjectParticipantRemove,
			domain.ProjectRoleView, domain.ProjectRoleAssign, domain.ProjectRoleUnassign,
			domain.ProjectIssueCreate, domain.ProjectIssueEdit,
		}},
	}
}
