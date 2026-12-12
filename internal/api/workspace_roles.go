package api

import (
	"context"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	generated "github.com/hedgehog-pm/roles-service/internal/generated/api/workspaceroles"
)

func (handler *RoleHandler) CreateWorkspaceRole(
	ctx context.Context,
	request generated.CreateWorkspaceRoleRequestObject,
) (generated.CreateWorkspaceRoleResponseObject, error) {
	body := request.Body

	value, err := handler.create(ctx, domain.WorkspaceRoles(request.WorkspaceID), body.Name, body.PermissionCodes)
	if err != nil {
		return nil, err
	}

	return generated.CreateWorkspaceRole201JSONResponse(handler.workspaceRoleDTO(value)), nil
}

func (handler *RoleHandler) GetWorkspaceRole(
	ctx context.Context,
	request generated.GetWorkspaceRoleRequestObject,
) (generated.GetWorkspaceRoleResponseObject, error) {
	value, err := handler.roles.Get(ctx, domain.WorkspaceRoles(request.WorkspaceID), request.RoleID)
	if err != nil {
		return nil, err
	}

	return generated.GetWorkspaceRole200JSONResponse(handler.workspaceRoleDTO(value)), nil
}

func (handler *RoleHandler) UpdateWorkspaceRole(
	ctx context.Context,
	request generated.UpdateWorkspaceRoleRequestObject,
) (generated.UpdateWorkspaceRoleResponseObject, error) {
	body := request.Body

	value, err := handler.update(
		ctx, domain.WorkspaceRoles(request.WorkspaceID), request.RoleID, body.ExpectedVersion, body.Name, body.PermissionCodes,
	)
	if err != nil {
		return nil, err
	}

	return generated.UpdateWorkspaceRole200JSONResponse(handler.workspaceRoleDTO(value)), nil
}

func (handler *RoleHandler) DeleteWorkspaceRole(
	ctx context.Context,
	request generated.DeleteWorkspaceRoleRequestObject,
) (generated.DeleteWorkspaceRoleResponseObject, error) {
	err := handler.roles.Delete(ctx, actorID(ctx), domain.WorkspaceRoles(request.WorkspaceID), request.RoleID, request.Params.ExpectedVersion)
	if err != nil {
		return nil, err
	}

	return generated.DeleteWorkspaceRole204Response{}, nil
}

func (handler *RoleHandler) ListWorkspaceRoles(
	ctx context.Context,
	request generated.ListWorkspaceRolesRequestObject,
) (generated.ListWorkspaceRolesResponseObject, error) {
	params := request.Params
	filter := roleListParams(params.Limit, params.Offset, params.Search, params.Sort, params.Direction, params.PermissionCode)

	values, err := handler.listRoles.Do(ctx, domain.WorkspaceRoles(request.WorkspaceID), filter)
	if err != nil {
		return nil, err
	}

	result := generated.ListWorkspaceRoles200JSONResponse{
		Items:  make([]generated.WorkspaceRole, 0, len(values.Items)),
		Total:  values.Total,
		Limit:  values.Limit,
		Offset: values.Offset,
	}
	for _, value := range values.Items {
		result.Items = append(result.Items, handler.workspaceRoleDTO(value))
	}

	return result, nil
}
