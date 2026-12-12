package assignmenttarget

import (
	"context"

	"github.com/hedgehog-pm/roles-service/internal/domain"
)

type roleReader interface {
	Get(ctx context.Context, id int) (*domain.Role, error)
	GetForUpdate(ctx context.Context, id int) (*domain.Role, error)
}

type resources interface {
	ProjectWorkspace(ctx context.Context, projectID int) (int, error)
	LockWorkspace(ctx context.Context, workspaceID int) error
}
