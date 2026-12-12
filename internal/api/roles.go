package api

import (
	"context"

	"github.com/samber/lo"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/common"
	"github.com/hedgehog-pm/roles-service/internal/pagination"
	"github.com/hedgehog-pm/roles-service/internal/usecase/createrole"
	"github.com/hedgehog-pm/roles-service/internal/usecase/listroles"
	"github.com/hedgehog-pm/roles-service/internal/usecase/permission"
	"github.com/hedgehog-pm/roles-service/internal/usecase/role"
	"github.com/hedgehog-pm/roles-service/internal/usecase/updaterole"
)

type RoleHandler struct {
	roles       *role.Usecase
	listRoles   *listroles.Usecase
	createRole  *createrole.Usecase
	updateRole  *updaterole.Usecase
	permissions *permission.Usecase
}

func NewRoleHandler(
	roles *role.Usecase,
	listRoles *listroles.Usecase,
	createRole *createrole.Usecase,
	updateRole *updaterole.Usecase,
	permissions *permission.Usecase,
) *RoleHandler {
	return &RoleHandler{
		roles:       roles,
		listRoles:   listRoles,
		createRole:  createRole,
		updateRole:  updateRole,
		permissions: permissions,
	}
}

func (handler *RoleHandler) create(
	ctx context.Context, catalog domain.RoleCatalog, name string, codes []string,
) (*domain.Role, error) {
	return handler.createRole.Do(ctx, actorID(ctx), createrole.Params{
		Catalog:         catalog,
		Name:            name,
		PermissionCodes: domain.PermissionCodes(codes),
	})
}

func (handler *RoleHandler) update(
	ctx context.Context, catalog domain.RoleCatalog, id int, version int64, name string, codes []string,
) (*domain.Role, error) {
	return handler.updateRole.Do(ctx, actorID(ctx), updaterole.Params{
		Catalog:         catalog,
		ID:              id,
		Version:         version,
		Name:            name,
		PermissionCodes: domain.PermissionCodes(codes),
	})
}

func roleListParams(
	limit, offset *int, search *string, sort *common.Sort, direction *common.Direction, code *string,
) listroles.Params {
	options := pagination.Options{
		Pagination: pageParams(limit, offset),
		Search:     lo.FromPtr(search),
		Sort:       string(lo.FromPtr(sort)),
		Direction:  string(lo.FromPtr(direction)),
	}

	return listroles.Params{
		Options:        options,
		PermissionCode: domain.PermissionCode(lo.FromPtr(code)),
	}
}
