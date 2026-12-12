package initsystem

import (
	"context"

	"github.com/hedgehog-pm/roles-service/internal/domain"
)

type templates interface {
	LockDefaults(ctx context.Context) error
	Defaults(ctx context.Context) ([]*domain.RoleTemplate, error)
	Insert(ctx context.Context, value *domain.RoleTemplate) (*domain.RoleTemplate, error)
}

type transactor interface {
	InTx(ctx context.Context, fn func(context.Context) error) error
}
