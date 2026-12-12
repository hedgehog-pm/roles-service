package api

import (
	"context"

	"github.com/samber/lo"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	generated "github.com/hedgehog-pm/roles-service/internal/generated/api/roletemplates"
	"github.com/hedgehog-pm/roles-service/internal/pagination"
	"github.com/hedgehog-pm/roles-service/internal/usecase/createtemplate"
	"github.com/hedgehog-pm/roles-service/internal/usecase/permission"
	"github.com/hedgehog-pm/roles-service/internal/usecase/roletemplate"
	"github.com/hedgehog-pm/roles-service/internal/usecase/updatetemplate"
)

type RoleTemplateHandler struct {
	templates      *roletemplate.Usecase
	createTemplate *createtemplate.Usecase
	updateTemplate *updatetemplate.Usecase
	permissions    *permission.Usecase
}

func NewRoleTemplateHandler(
	templates *roletemplate.Usecase,
	createTemplate *createtemplate.Usecase,
	updateTemplate *updatetemplate.Usecase,
	permissions *permission.Usecase,
) *RoleTemplateHandler {
	return &RoleTemplateHandler{
		templates:      templates,
		createTemplate: createTemplate,
		updateTemplate: updateTemplate,
		permissions:    permissions,
	}
}

func (handler *RoleTemplateHandler) CreateTemplate(
	ctx context.Context,
	request generated.CreateTemplateRequestObject,
) (generated.CreateTemplateResponseObject, error) {
	actor := actorID(ctx)
	body := request.Body

	value, err := handler.createTemplate.Do(ctx, actor, createtemplate.Params{
		Name:            body.Name,
		TargetScopeType: domain.ScopeType(body.TargetScopeType),
		PermissionCodes: domain.PermissionCodes(body.PermissionCodes),
	})
	if err != nil {
		return nil, err
	}

	return generated.CreateTemplate201JSONResponse(handler.templateDTO(value)), nil
}

func (handler *RoleTemplateHandler) GetTemplate(
	ctx context.Context,
	request generated.GetTemplateRequestObject,
) (generated.GetTemplateResponseObject, error) {
	value, err := handler.templates.Get(ctx, request.ID)
	if err != nil {
		return nil, err
	}

	return generated.GetTemplate200JSONResponse(handler.templateDTO(value)), nil
}

func (handler *RoleTemplateHandler) UpdateTemplate(
	ctx context.Context,
	request generated.UpdateTemplateRequestObject,
) (generated.UpdateTemplateResponseObject, error) {
	actor := actorID(ctx)
	body := request.Body

	value, err := handler.updateTemplate.Do(ctx, actor, updatetemplate.Params{
		ID:              request.ID,
		Version:         body.ExpectedVersion,
		Name:            body.Name,
		PermissionCodes: domain.PermissionCodes(body.PermissionCodes),
	})
	if err != nil {
		return nil, err
	}

	return generated.UpdateTemplate200JSONResponse(handler.templateDTO(value)), nil
}

func (handler *RoleTemplateHandler) DeleteTemplate(
	ctx context.Context,
	request generated.DeleteTemplateRequestObject,
) (generated.DeleteTemplateResponseObject, error) {
	actor := actorID(ctx)

	if err := handler.templates.Delete(ctx, actor, request.ID, request.Params.ExpectedVersion); err != nil {
		return nil, err
	}

	return generated.DeleteTemplate204Response{}, nil
}

func (handler *RoleTemplateHandler) ListTemplates(
	ctx context.Context,
	request generated.ListTemplatesRequestObject,
) (generated.ListTemplatesResponseObject, error) {
	params := request.Params
	filter := roletemplate.Filter{TargetScopeType: domain.ScopeType(params.TargetScopeType)}
	options := pagination.Options{
		Pagination: pageParams(params.Limit, params.Offset),
		Search:     lo.FromPtr(params.Search),
		Sort:       string(lo.FromPtr(params.Sort)),
		Direction:  string(lo.FromPtr(params.Direction)),
	}

	values, err := handler.templates.Page(ctx, filter, options)
	if err != nil {
		return nil, err
	}

	result := generated.ListTemplates200JSONResponse{
		Items:  make([]generated.RoleTemplate, 0, len(values.Items)),
		Total:  values.Total,
		Limit:  values.Limit,
		Offset: values.Offset,
	}
	for _, v := range values.Items {
		result.Items = append(result.Items, handler.templateDTO(v))
	}

	return result, nil
}
