package roleassignment

import (
	"context"

	"github.com/hedgehog-pm/roles-service/internal/domain"
)

type repository interface {
	Revoke(ctx context.Context, roleID, userID int, target domain.Scope) error
}
type transactor interface {
	InTx(ctx context.Context, fn func(context.Context) error) error
}
