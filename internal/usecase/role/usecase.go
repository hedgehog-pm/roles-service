package role

import (
	"context"

	"github.com/hedgehog-pm/roles-service/internal/domain"
)

type Usecase struct {
	repository repository
	transactor transactor
}

func New(repository repository, transactor transactor) *Usecase {
	return &Usecase{repository: repository, transactor: transactor}
}

func (s *Usecase) Get(ctx context.Context, catalog domain.RoleCatalog, id int) (*domain.Role, error) {
	if id <= 0 {
		return nil, domain.FieldError(domain.CodeInvalidInput, "id", "ID must be positive")
	}

	value, err := s.repository.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	if !catalog.Contains(value) {
		return nil, domain.ErrNotFound
	}

	return value, nil
}

func (s *Usecase) Delete(ctx context.Context, actorID int, catalog domain.RoleCatalog, id int, version int64) error {
	if actorID <= 0 {
		return domain.NewError(domain.CodeInvalidInput, "actor ID must be positive")
	}

	if id <= 0 {
		return domain.FieldError(domain.CodeInvalidInput, "id", "ID must be positive")
	}

	if version < 1 {
		return domain.NewError(domain.CodeInvalidInput, "version must be positive")
	}

	return s.transactor.InTx(ctx, func(ctx context.Context) error {
		value, err := s.repository.GetForUpdate(ctx, id)
		if err != nil {
			return err
		}

		if !catalog.Contains(value) {
			return domain.ErrNotFound
		}

		if value.Kind != domain.CustomRole {
			return domain.ErrProtected
		}

		if value.Version != version {
			return domain.ErrConflict
		}

		return s.repository.Delete(ctx, value)
	})
}
