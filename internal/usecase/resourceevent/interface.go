package resourceevent

import (
	"context"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	"github.com/hedgehog-pm/roles-service/internal/usecase/assignrole"
)

type transactor interface {
	InTx(ctx context.Context, fn func(context.Context) error) error
}

type templates interface {
	Defaults(ctx context.Context) ([]*domain.RoleTemplate, error)
}

type roles interface {
	Builtin(ctx context.Context, workspaceID int, key domain.RoleKind) (*domain.Role, error)
	Insert(ctx context.Context, role *domain.Role) (*domain.Role, error)
}

type resources interface {
	RegisterWorkspace(ctx context.Context, workspaceID int) (bool, error)
	RegisterProject(ctx context.Context, projectID, workspaceID int) (bool, error)
	ProjectWorkspace(ctx context.Context, projectID int) (int, error)
	LockWorkspace(ctx context.Context, workspaceID int) error
}

type assignments interface {
	Ensure(ctx context.Context, value domain.RoleAssignment, role *domain.Role) (assignrole.Result, error)
	RemoveMember(ctx context.Context, userID int, target domain.Scope) error
	RecordEvent(ctx context.Context, eventID, operation string, target domain.Scope, userID, roleID int) (bool, error)
}
