package assignrole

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

type Result struct {
	Assignment domain.RoleAssignment
	Created    bool
}

func New(repository repository, transactor transactor, targets assignmenttarget.Resolver) *Usecase {
	return &Usecase{repository: repository, transactor: transactor, targets: targets}
}

func (usecase *Usecase) Do(ctx context.Context, actorID, roleID, userID int, target domain.Scope) (Result, error) {
	var result Result

	err := usecase.transactor.InTx(ctx, func(ctx context.Context) error {
		role, resolved, err := usecase.targets.Manual(ctx, roleID, target)
		if err != nil {
			return err
		}

		assignment, err := domain.NewRoleAssignment(roleID, userID, actorID, resolved)
		if err != nil {
			return err
		}

		if err := usecase.checkMembership(ctx, userID, role.DefinedIn, resolved); err != nil {
			return err
		}

		result, err = usecase.repository.Ensure(ctx, assignment, role)

		return err
	})
	if err != nil {
		return Result{}, err
	}

	return result, nil
}

func (usecase *Usecase) checkMembership(ctx context.Context, userID int, definedIn, target domain.Scope) error {
	if target.Type == domain.ScopeSystem {
		return nil
	}

	if target.Type == domain.ScopeProject {
		if err := usecase.requireMember(ctx, userID, target, domain.ProjectParticipant); err != nil {
			return err
		}
	}

	return usecase.requireMember(ctx, userID, definedIn, domain.WorkspaceParticipant)
}

func (usecase *Usecase) requireMember(ctx context.Context, userID int, target domain.Scope, key domain.RoleKind) error {
	member, err := usecase.repository.IsMember(ctx, userID, target, key)
	if err != nil {
		return err
	}

	if !member {
		return domain.FieldError(domain.CodeInvalidInput, "user_id", "user must be an active member")
	}

	return nil
}
