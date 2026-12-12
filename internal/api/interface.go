package api

import (
	"github.com/hedgehog-pm/roles-service/internal/generated/api/projectroles"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/systemroles"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/workspaceroles"
)

type roleHandler interface {
	systemroles.StrictServerInterface
	workspaceroles.StrictServerInterface
	projectroles.StrictServerInterface
}
