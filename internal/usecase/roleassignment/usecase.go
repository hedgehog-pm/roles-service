package roleassignment

import (
	"context"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	"github.com/hedgehog-pm/roles-service/internal/usecase/assignmenttarget"
)

type Usecase struct {
	repository repository
	transactor transactor
	targets    assignmenttarget.Resolver
}

func New(repository repository, transactor transactor, targets assignmenttarget.Resolver) *Usecase {
	return &Usecase{repository: repository, transactor: transactor, targets: targets}
}

func (s *Usecase) Revoke(ctx context.Context, actorID, roleID, userID int, target domain.Scope) error {
	if actorID <= 0 || roleID <= 0 || userID <= 0 {
		return domain.NewError(domain.CodeInvalidInput, "assignment IDs must be positive")
	}

	return s.transactor.InTx(ctx, func(ctx context.Context) error {
		_, resolved, err := s.targets.Manual(ctx, roleID, target)
		if err != nil {
			return err
		}

		return s.repository.Revoke(ctx, roleID, userID, resolved)
	})
}
