package listroleassignments

import (
	"time"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	"github.com/hedgehog-pm/roles-service/internal/pagination"
)

type (
	Params struct {
		RoleID int
		UserID int
		Target domain.Scope
		pagination.Pagination
	}
	Assignment struct {
		RoleID      int
		UserID      int
		RoleName    string
		Target      domain.Scope
		WorkspaceID int
		AssignedBy  int
		AssignedAt  time.Time
	}
)
