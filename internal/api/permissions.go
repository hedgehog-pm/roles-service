package api

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	generated "github.com/hedgehog-pm/roles-service/internal/generated/api/permissions"
	"github.com/hedgehog-pm/roles-service/internal/usecase/permission"
)

type PermissionHandler struct {
	permissions *permission.Usecase
}

func NewPermissionHandler(permissions *permission.Usecase) *PermissionHandler {
	return &PermissionHandler{permissions: permissions}
}

func (handler *PermissionHandler) ListPermissions(
	_ context.Context,
	request generated.ListPermissionsRequestObject,
) (generated.ListPermissionsResponseObject, error) {
	values, err := handler.permissions.List(domain.ScopeType(request.Params.ScopeType))
	if err != nil {
		return nil, err
	}

	return generated.ListPermissions200JSONResponse(catalogPermissions(values)), nil
}

func (handler *PermissionHandler) GetMySystemPermissions(
	_ context.Context,
	_ generated.GetMySystemPermissionsRequestObject,
) (generated.GetMySystemPermissionsResponseObject, error) {
	return nil, echo.NewHTTPError(http.StatusServiceUnavailable, "effective permissions are not configured")
}

func (handler *PermissionHandler) GetMyWorkspacePermissions(
	_ context.Context,
	_ generated.GetMyWorkspacePermissionsRequestObject,
) (generated.GetMyWorkspacePermissionsResponseObject, error) {
	return nil, echo.NewHTTPError(http.StatusServiceUnavailable, "effective permissions are not configured")
}

func (handler *PermissionHandler) GetMyProjectPermissions(
	_ context.Context,
	_ generated.GetMyProjectPermissionsRequestObject,
) (generated.GetMyProjectPermissionsResponseObject, error) {
	return nil, echo.NewHTTPError(http.StatusServiceUnavailable, "effective permissions are not configured")
}
