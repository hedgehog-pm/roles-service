package assignrole

import (
	"context"

	"github.com/hedgehog-pm/roles-service/internal/domain"
)

type (
	repository interface {
		Ensure(ctx context.Context, value domain.RoleAssignment, role *domain.Role) (Result, error)
		IsMember(ctx context.Context, userID int, target domain.Scope, key domain.RoleKind) (bool, error)
	}
	transactor interface {
		InTx(ctx context.Context, fn func(ctx context.Context) error) error
	}
)
