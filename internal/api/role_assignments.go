package api

import (
	"context"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/common"
	generated "github.com/hedgehog-pm/roles-service/internal/generated/api/roleassignments"
	"github.com/hedgehog-pm/roles-service/internal/pagination"
	"github.com/hedgehog-pm/roles-service/internal/usecase/assignrole"
	"github.com/hedgehog-pm/roles-service/internal/usecase/listroleassignments"
	"github.com/hedgehog-pm/roles-service/internal/usecase/roleassignment"
)

type RoleAssignmentHandler struct {
	assignRole      *assignrole.Usecase
	assignments     *roleassignment.Usecase
	listAssignments *listroleassignments.Usecase
}

func NewRoleAssignmentHandler(
	assignRole *assignrole.Usecase,
	assignments *roleassignment.Usecase,
	listAssignments *listroleassignments.Usecase,
) *RoleAssignmentHandler {
	return &RoleAssignmentHandler{
		assignRole:      assignRole,
		assignments:     assignments,
		listAssignments: listAssignments,
	}
}

func (handler *RoleAssignmentHandler) listByRole(
	ctx context.Context, target domain.Scope, roleID int, page pagination.Pagination,
) (generated.AssignmentPage, error) {
	values, err := handler.listAssignments.Do(ctx, listroleassignments.Params{
		RoleID: roleID, Target: target, Pagination: page,
	})
	if err != nil {
		return generated.AssignmentPage{}, err
	}

	result := generated.AssignmentPage{
		Items: make([]generated.RoleAssignment, 0, len(values.Items)), Total: values.Total, Limit: values.Limit, Offset: values.Offset,
	}
	for _, value := range values.Items {
		result.Items = append(result.Items, generated.RoleAssignment{
			RoleID: value.RoleID, UserID: value.UserID, AssignedBy: value.AssignedBy, AssignedAt: value.AssignedAt,
			TargetType: common.ScopeType(value.Target.Type), TargetID: value.Target.ID,
		})
	}

	return result, nil
}

func (handler *RoleAssignmentHandler) listByTarget(
	ctx context.Context, target domain.Scope, userID int, page pagination.Pagination,
) (generated.UserRoleAssignmentPage, error) {
	values, err := handler.listAssignments.Do(ctx, listroleassignments.Params{
		UserID: userID, Target: target, Pagination: page,
	})
	if err != nil {
		return generated.UserRoleAssignmentPage{}, err
	}

	result := generated.UserRoleAssignmentPage{
		Items: make([]generated.UserRoleAssignment, 0, len(values.Items)), Total: values.Total, Limit: values.Limit, Offset: values.Offset,
	}
	for _, value := range values.Items {
		item := generated.UserRoleAssignment{
			RoleID: value.RoleID, UserID: value.UserID, RoleName: value.RoleName,
			TargetType: common.ScopeType(value.Target.Type), TargetID: value.Target.ID,
			AssignedBy: value.AssignedBy, AssignedAt: value.AssignedAt,
		}
		if value.WorkspaceID != 0 {
			item.WorkspaceID = new(value.WorkspaceID)
		}

		result.Items = append(result.Items, item)
	}

	return result, nil
}

func (handler *RoleAssignmentHandler) AssignSystemRole(
	ctx context.Context,
	request generated.AssignSystemRoleRequestObject,
) (generated.AssignSystemRoleResponseObject, error) {
	target := domain.System()

	result, err := handler.assignRole.Do(ctx, actorID(ctx), request.RoleID, request.UserID, target)
	if err != nil {
		return nil, err
	}

	value := assignmentDTO(result.Assignment)
	if result.Created {
		return generated.AssignSystemRole201JSONResponse(value), nil
	}

	return generated.AssignSystemRole200JSONResponse(value), nil
}

func (handler *RoleAssignmentHandler) RevokeSystemRole(
	ctx context.Context,
	request generated.RevokeSystemRoleRequestObject,
) (generated.RevokeSystemRoleResponseObject, error) {
	target := domain.System()
	if err := handler.assignments.Revoke(ctx, actorID(ctx), request.RoleID, request.UserID, target); err != nil {
		return nil, err
	}

	return generated.RevokeSystemRole204Response{}, nil
}

func (handler *RoleAssignmentHandler) ListSystemRoleAssignments(
	ctx context.Context,
	request generated.ListSystemRoleAssignmentsRequestObject,
) (generated.ListSystemRoleAssignmentsResponseObject, error) {
	target := domain.System()
	page, err := handler.listByRole(ctx, target, request.RoleID, pageParams(request.Params.Limit, request.Params.Offset))

	return generated.ListSystemRoleAssignments200JSONResponse(page), err
}

func (handler *RoleAssignmentHandler) ListSystemUserAssignments(
	ctx context.Context,
	request generated.ListSystemUserAssignmentsRequestObject,
) (generated.ListSystemUserAssignmentsResponseObject, error) {
	target := domain.System()
	page, err := handler.listByTarget(ctx, target, request.UserID, pageParams(request.Params.Limit, request.Params.Offset))

	return generated.ListSystemUserAssignments200JSONResponse(page), err
}

func (handler *RoleAssignmentHandler) ListSystemAssignments(
	ctx context.Context,
	request generated.ListSystemAssignmentsRequestObject,
) (generated.ListSystemAssignmentsResponseObject, error) {
	target := domain.System()
	page, err := handler.listByTarget(ctx, target, 0, pageParams(request.Params.Limit, request.Params.Offset))

	return generated.ListSystemAssignments200JSONResponse(page), err
}

func (handler *RoleAssignmentHandler) AssignWorkspaceRole(
	ctx context.Context,
	request generated.AssignWorkspaceRoleRequestObject,
) (generated.AssignWorkspaceRoleResponseObject, error) {
	target := domain.Scope{Type: domain.ScopeWorkspace, ID: request.WorkspaceID}

	result, err := handler.assignRole.Do(ctx, actorID(ctx), request.RoleID, request.UserID, target)
	if err != nil {
		return nil, err
	}

	value := assignmentDTO(result.Assignment)
	if result.Created {
		return generated.AssignWorkspaceRole201JSONResponse(value), nil
	}

	return generated.AssignWorkspaceRole200JSONResponse(value), nil
}

func (handler *RoleAssignmentHandler) RevokeWorkspaceRole(
	ctx context.Context,
	request generated.RevokeWorkspaceRoleRequestObject,
) (generated.RevokeWorkspaceRoleResponseObject, error) {
	target := domain.Scope{Type: domain.ScopeWorkspace, ID: request.WorkspaceID}
	if err := handler.assignments.Revoke(ctx, actorID(ctx), request.RoleID, request.UserID, target); err != nil {
		return nil, err
	}

	return generated.RevokeWorkspaceRole204Response{}, nil
}

func (handler *RoleAssignmentHandler) ListWorkspaceRoleAssignments(
	ctx context.Context,
	request generated.ListWorkspaceRoleAssignmentsRequestObject,
) (generated.ListWorkspaceRoleAssignmentsResponseObject, error) {
	target := domain.Scope{Type: domain.ScopeWorkspace, ID: request.WorkspaceID}
	page, err := handler.listByRole(ctx, target, request.RoleID, pageParams(request.Params.Limit, request.Params.Offset))

	return generated.ListWorkspaceRoleAssignments200JSONResponse(page), err
}

func (handler *RoleAssignmentHandler) ListWorkspaceUserAssignments(
	ctx context.Context,
	request generated.ListWorkspaceUserAssignmentsRequestObject,
) (generated.ListWorkspaceUserAssignmentsResponseObject, error) {
	target := domain.Scope{Type: domain.ScopeWorkspace, ID: request.WorkspaceID}
	page, err := handler.listByTarget(ctx, target, request.UserID, pageParams(request.Params.Limit, request.Params.Offset))

	return generated.ListWorkspaceUserAssignments200JSONResponse(page), err
}

func (handler *RoleAssignmentHandler) ListWorkspaceAssignments(
	ctx context.Context,
	request generated.ListWorkspaceAssignmentsRequestObject,
) (generated.ListWorkspaceAssignmentsResponseObject, error) {
	target := domain.Scope{Type: domain.ScopeWorkspace, ID: request.WorkspaceID}
	page, err := handler.listByTarget(ctx, target, 0, pageParams(request.Params.Limit, request.Params.Offset))

	return generated.ListWorkspaceAssignments200JSONResponse(page), err
}

func (handler *RoleAssignmentHandler) AssignProjectRole(
	ctx context.Context,
	request generated.AssignProjectRoleRequestObject,
) (generated.AssignProjectRoleResponseObject, error) {
	target := domain.Scope{Type: domain.ScopeProject, ID: request.ProjectID}

	result, err := handler.assignRole.Do(ctx, actorID(ctx), request.RoleID, request.UserID, target)
	if err != nil {
		return nil, err
	}

	value := assignmentDTO(result.Assignment)
	if result.Created {
		return generated.AssignProjectRole201JSONResponse(value), nil
	}

	return generated.AssignProjectRole200JSONResponse(value), nil
}

func (handler *RoleAssignmentHandler) RevokeProjectRole(
	ctx context.Context,
	request generated.RevokeProjectRoleRequestObject,
) (generated.RevokeProjectRoleResponseObject, error) {
	target := domain.Scope{Type: domain.ScopeProject, ID: request.ProjectID}
	if err := handler.assignments.Revoke(ctx, actorID(ctx), request.RoleID, request.UserID, target); err != nil {
		return nil, err
	}

	return generated.RevokeProjectRole204Response{}, nil
}

func (handler *RoleAssignmentHandler) ListProjectRoleAssignments(
	ctx context.Context,
	request generated.ListProjectRoleAssignmentsRequestObject,
) (generated.ListProjectRoleAssignmentsResponseObject, error) {
	target := domain.Scope{Type: domain.ScopeProject, ID: request.ProjectID}
	page, err := handler.listByRole(ctx, target, request.RoleID, pageParams(request.Params.Limit, request.Params.Offset))

	return generated.ListProjectRoleAssignments200JSONResponse(page), err
}

func (handler *RoleAssignmentHandler) ListProjectUserAssignments(
	ctx context.Context,
	request generated.ListProjectUserAssignmentsRequestObject,
) (generated.ListProjectUserAssignmentsResponseObject, error) {
	target := domain.Scope{Type: domain.ScopeProject, ID: request.ProjectID}
	page, err := handler.listByTarget(ctx, target, request.UserID, pageParams(request.Params.Limit, request.Params.Offset))

	return generated.ListProjectUserAssignments200JSONResponse(page), err
}

func (handler *RoleAssignmentHandler) ListProjectAssignments(
	ctx context.Context,
	request generated.ListProjectAssignmentsRequestObject,
) (generated.ListProjectAssignmentsResponseObject, error) {
	target := domain.Scope{Type: domain.ScopeProject, ID: request.ProjectID}
	page, err := handler.listByTarget(ctx, target, 0, pageParams(request.Params.Limit, request.Params.Offset))

	return generated.ListProjectAssignments200JSONResponse(page), err
}
