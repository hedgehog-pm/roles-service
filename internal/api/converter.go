package api

import (
	"github.com/samber/lo"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/common"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/projectroles"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/roleassignments"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/roletemplates"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/systemroles"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/workspaceroles"
	"github.com/hedgehog-pm/roles-service/internal/usecase/permission"
)

func (handler *RoleHandler) systemRoleDTO(value *domain.Role) systemroles.SystemRole {
	return systemroles.SystemRole{
		ID:          value.ID,
		Name:        value.Name,
		Permissions: permissionDTO(handler.permissions, value.Permissions),
		Version:     value.Version,
		CreatedBy:   value.CreatedBy,
		CreatedAt:   value.CreatedAt,
		UpdatedAt:   value.UpdatedAt,
	}
}

func (handler *RoleHandler) workspaceRoleDTO(value *domain.Role) workspaceroles.WorkspaceRole {
	return workspaceroles.WorkspaceRole{
		ID:          value.ID,
		Name:        value.Name,
		WorkspaceID: value.DefinedIn.ID,
		Kind:        workspaceroles.RoleKind(value.Kind),
		Permissions: permissionDTO(handler.permissions, value.Permissions),
		Version:     value.Version,
		CreatedBy:   value.CreatedBy,
		CreatedAt:   value.CreatedAt,
		UpdatedAt:   value.UpdatedAt,
	}
}

func (handler *RoleHandler) projectRoleDTO(value *domain.Role) projectroles.ProjectRole {
	return projectroles.ProjectRole{
		ID:          value.ID,
		Name:        value.Name,
		WorkspaceID: value.DefinedIn.ID,
		Kind:        projectroles.RoleKind(value.Kind),
		Permissions: permissionDTO(handler.permissions, value.Permissions),
		Version:     value.Version,
		CreatedBy:   value.CreatedBy,
		CreatedAt:   value.CreatedAt,
		UpdatedAt:   value.UpdatedAt,
	}
}

func (handler *RoleTemplateHandler) templateDTO(value *domain.RoleTemplate) roletemplates.RoleTemplate {
	result := roletemplates.RoleTemplate{
		ID:              value.ID,
		Name:            value.Name,
		TargetScopeType: common.ScopeType(value.TargetScopeType),
		Permissions:     catalogPermissions(handler.permissions.Describe(value.Permissions)),
		Version:         value.Version,
		CreatedBy:       value.CreatedBy,
		CreatedAt:       value.CreatedAt,
		UpdatedAt:       value.UpdatedAt,
	}
	if value.DefaultFor != "" {
		result.DefaultFor = new(roletemplates.DefaultFor(value.DefaultFor))
	}

	return result
}

func permissionDTO(permissions *permission.Usecase, set domain.PermissionSet) []common.Permission {
	return lo.Map(permissions.Describe(set), func(value domain.PermissionDescriptor, _ int) common.Permission {
		return common.Permission{
			Code: string(value.Code), Title: value.Title, Description: value.Description, Group: value.Group,
		}
	})
}

func catalogPermissions(values []domain.PermissionDescriptor) []common.CatalogPermission {
	return lo.Map(values, func(value domain.PermissionDescriptor, _ int) common.CatalogPermission {
		return common.CatalogPermission{
			Code: string(value.Code), Title: value.Title, Description: value.Description, Group: value.Group,
			ScopeType: common.ScopeType(value.ScopeType),
		}
	})
}

func assignmentDTO(value domain.RoleAssignment) roleassignments.RoleAssignment {
	target := value.Target()

	return roleassignments.RoleAssignment{
		RoleID: value.RoleID(), UserID: value.UserID(), AssignedBy: value.AssignedBy(), AssignedAt: value.AssignedAt(),
		TargetType: common.ScopeType(target.Type), TargetID: target.ID,
	}
}
