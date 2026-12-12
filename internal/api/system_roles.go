package api

import (
	"context"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	generated "github.com/hedgehog-pm/roles-service/internal/generated/api/systemroles"
)

func (handler *RoleHandler) CreateSystemRole(
	ctx context.Context,
	request generated.CreateSystemRoleRequestObject,
) (generated.CreateSystemRoleResponseObject, error) {
	body := request.Body

	value, err := handler.create(ctx, domain.SystemRoles(), body.Name, body.PermissionCodes)
	if err != nil {
		return nil, err
	}

	return generated.CreateSystemRole201JSONResponse(handler.systemRoleDTO(value)), nil
}

func (handler *RoleHandler) GetSystemRole(
	ctx context.Context,
	request generated.GetSystemRoleRequestObject,
) (generated.GetSystemRoleResponseObject, error) {
	value, err := handler.roles.Get(ctx, domain.SystemRoles(), request.RoleID)
	if err != nil {
		return nil, err
	}

	return generated.GetSystemRole200JSONResponse(handler.systemRoleDTO(value)), nil
}

func (handler *RoleHandler) UpdateSystemRole(
	ctx context.Context,
	request generated.UpdateSystemRoleRequestObject,
) (generated.UpdateSystemRoleResponseObject, error) {
	body := request.Body

	value, err := handler.update(
		ctx, domain.SystemRoles(), request.RoleID, body.ExpectedVersion, body.Name, body.PermissionCodes,
	)
	if err != nil {
		return nil, err
	}

	return generated.UpdateSystemRole200JSONResponse(handler.systemRoleDTO(value)), nil
}

func (handler *RoleHandler) DeleteSystemRole(
	ctx context.Context,
	request generated.DeleteSystemRoleRequestObject,
) (generated.DeleteSystemRoleResponseObject, error) {
	err := handler.roles.Delete(ctx, actorID(ctx), domain.SystemRoles(), request.RoleID, request.Params.ExpectedVersion)
	if err != nil {
		return nil, err
	}

	return generated.DeleteSystemRole204Response{}, nil
}

func (handler *RoleHandler) ListSystemRoles(
	ctx context.Context,
	request generated.ListSystemRolesRequestObject,
) (generated.ListSystemRolesResponseObject, error) {
	params := request.Params
	filter := roleListParams(params.Limit, params.Offset, params.Search, params.Sort, params.Direction, params.PermissionCode)

	values, err := handler.listRoles.Do(ctx, domain.SystemRoles(), filter)
	if err != nil {
		return nil, err
	}

	result := generated.ListSystemRoles200JSONResponse{
		Items:  make([]generated.SystemRole, 0, len(values.Items)),
		Total:  values.Total,
		Limit:  values.Limit,
		Offset: values.Offset,
	}
	for _, value := range values.Items {
		result.Items = append(result.Items, handler.systemRoleDTO(value))
	}

	return result, nil
}
