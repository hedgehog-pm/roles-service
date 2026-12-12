package initsystem

import (
	"context"

	"github.com/hedgehog-pm/roles-service/internal/domain"
)

type Usecase struct {
	templates  templates
	transactor transactor
	catalog    domain.PermissionCatalog
}

func New(templates templates, transactor transactor, catalog domain.PermissionCatalog) *Usecase {
	return &Usecase{templates: templates, transactor: transactor, catalog: catalog}
}

func (usecase *Usecase) Do(ctx context.Context, actorID int) error {
	return usecase.transactor.InTx(ctx, func(ctx context.Context) error {
		if err := usecase.templates.LockDefaults(ctx); err != nil {
			return err
		}

		existing, err := usecase.templates.Defaults(ctx)
		if err != nil {
			return err
		}

		defaults := proposedDefaults()
		if len(existing) == len(defaults) {
			return nil
		}

		if len(existing) != 0 {
			return domain.ErrConflict
		}

		for _, entry := range defaults {
			scopeType := entry.key.ScopeType()

			permissions, err := usecase.catalog.NewSet(scopeType, entry.codes)
			if err != nil {
				return err
			}

			template, err := domain.NewRoleTemplate(entry.name, scopeType, permissions, actorID)
			if err != nil {
				return err
			}

			template.DefaultFor = entry.key
			if _, err := usecase.templates.Insert(ctx, template); err != nil {
				return err
			}
		}

		return nil
	})
}
