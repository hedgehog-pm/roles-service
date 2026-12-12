package api

import (
	"context"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	generated "github.com/hedgehog-pm/roles-service/internal/generated/api/projectroles"
)

func (handler *RoleHandler) CreateProjectRole(
	ctx context.Context,
	request generated.CreateProjectRoleRequestObject,
) (generated.CreateProjectRoleResponseObject, error) {
	body := request.Body

	value, err := handler.create(ctx, domain.ProjectRoles(request.WorkspaceID), body.Name, body.PermissionCodes)
	if err != nil {
		return nil, err
	}

	return generated.CreateProjectRole201JSONResponse(handler.projectRoleDTO(value)), nil
}

func (handler *RoleHandler) GetProjectRole(
	ctx context.Context,
	request generated.GetProjectRoleRequestObject,
) (generated.GetProjectRoleResponseObject, error) {
	value, err := handler.roles.Get(ctx, domain.ProjectRoles(request.WorkspaceID), request.RoleID)
	if err != nil {
		return nil, err
	}

	return generated.GetProjectRole200JSONResponse(handler.projectRoleDTO(value)), nil
}

func (handler *RoleHandler) UpdateProjectRole(
	ctx context.Context,
	request generated.UpdateProjectRoleRequestObject,
) (generated.UpdateProjectRoleResponseObject, error) {
	body := request.Body

	value, err := handler.update(
		ctx, domain.ProjectRoles(request.WorkspaceID), request.RoleID, body.ExpectedVersion, body.Name, body.PermissionCodes,
	)
	if err != nil {
		return nil, err
	}

	return generated.UpdateProjectRole200JSONResponse(handler.projectRoleDTO(value)), nil
}

func (handler *RoleHandler) DeleteProjectRole(
	ctx context.Context,
	request generated.DeleteProjectRoleRequestObject,
) (generated.DeleteProjectRoleResponseObject, error) {
	err := handler.roles.Delete(ctx, actorID(ctx), domain.ProjectRoles(request.WorkspaceID), request.RoleID, request.Params.ExpectedVersion)
	if err != nil {
		return nil, err
	}

	return generated.DeleteProjectRole204Response{}, nil
}

func (handler *RoleHandler) ListProjectRoles(
	ctx context.Context,
	request generated.ListProjectRolesRequestObject,
) (generated.ListProjectRolesResponseObject, error) {
	params := request.Params
	filter := roleListParams(params.Limit, params.Offset, params.Search, params.Sort, params.Direction, params.PermissionCode)

	values, err := handler.listRoles.Do(ctx, domain.ProjectRoles(request.WorkspaceID), filter)
	if err != nil {
		return nil, err
	}

	result := generated.ListProjectRoles200JSONResponse{
		Items:  make([]generated.ProjectRole, 0, len(values.Items)),
		Total:  values.Total,
		Limit:  values.Limit,
		Offset: values.Offset,
	}
	for _, value := range values.Items {
		result.Items = append(result.Items, handler.projectRoleDTO(value))
	}

	return result, nil
}
