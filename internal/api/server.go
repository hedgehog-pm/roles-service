package api

import (
	"fmt"

	"github.com/labstack/echo/v5"
	middleware "github.com/oapi-codegen/echo-v5-middleware"

	"github.com/hedgehog-pm/roles-service/internal/generated/api/permissions"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/projectroles"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/roleassignments"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/roletemplates"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/systemroles"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/workspaceroles"
)

func NewServer(
	roles roleHandler,
	templates roletemplates.StrictServerInterface,
	assignments roleassignments.StrictServerInterface,
	catalog permissions.StrictServerInterface,
) (*echo.Echo, error) {
	server := echo.New()
	server.HTTPErrorHandler = HTTPErrorHandler

	systemrolesSpec, err := systemroles.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load systemroles OpenAPI contract: %w", err)
	}

	systemroles.RegisterHandlers(
		server.Group("", middleware.OapiRequestValidator(systemrolesSpec)),
		systemroles.NewStrictHandler(roles, nil),
	)

	workspacerolesSpec, err := workspaceroles.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load workspaceroles OpenAPI contract: %w", err)
	}

	workspaceroles.RegisterHandlers(
		server.Group("", middleware.OapiRequestValidator(workspacerolesSpec)),
		workspaceroles.NewStrictHandler(roles, nil),
	)

	projectrolesSpec, err := projectroles.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load projectroles OpenAPI contract: %w", err)
	}

	projectroles.RegisterHandlers(
		server.Group("", middleware.OapiRequestValidator(projectrolesSpec)),
		projectroles.NewStrictHandler(roles, nil),
	)

	roletemplatesSpec, err := roletemplates.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load roletemplates OpenAPI contract: %w", err)
	}

	roletemplates.RegisterHandlers(
		server.Group("", middleware.OapiRequestValidator(roletemplatesSpec)),
		roletemplates.NewStrictHandler(templates, nil),
	)

	roleassignmentsSpec, err := roleassignments.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load roleassignments OpenAPI contract: %w", err)
	}

	roleassignments.RegisterHandlers(
		server.Group("", middleware.OapiRequestValidator(roleassignmentsSpec)),
		roleassignments.NewStrictHandler(assignments, nil),
	)

	permissionsSpec, err := permissions.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load permissions OpenAPI contract: %w", err)
	}

	permissions.RegisterHandlers(
		server.Group("", middleware.OapiRequestValidator(permissionsSpec)),
		permissions.NewStrictHandler(catalog, nil),
	)

	return server, nil
}
