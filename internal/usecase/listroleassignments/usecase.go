package listroleassignments

import (
	"context"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	"github.com/hedgehog-pm/roles-service/internal/pagination"
	"github.com/hedgehog-pm/roles-service/internal/usecase/assignmenttarget"
)

type Usecase struct {
	reader     reader
	transactor transactor
	targets    assignmenttarget.Resolver
}

func New(reader reader, transactor transactor, targets assignmenttarget.Resolver) *Usecase {
	return &Usecase{reader: reader, transactor: transactor, targets: targets}
}

func (usecase *Usecase) Do(ctx context.Context, filter Params) (pagination.Page[Assignment], error) {
	if filter.RoleID < 0 || filter.UserID < 0 {
		return pagination.Page[Assignment]{}, domain.NewError(domain.CodeInvalidInput, "invalid role or user ID")
	}

	if err := filter.Validate(); err != nil {
		return pagination.Page[Assignment]{}, err
	}

	var result pagination.Page[Assignment]

	err := usecase.transactor.InReadTx(ctx, func(ctx context.Context) error {
		if filter.RoleID != 0 {
			_, target, err := usecase.targets.Resolve(ctx, filter.RoleID, filter.Target)
			if err != nil {
				return err
			}

			filter.Target = target
		} else if err := filter.Target.Validate(); err != nil {
			return err
		}

		var err error

		result, err = usecase.reader.Page(ctx, filter)

		return err
	})

	return result, err
}
