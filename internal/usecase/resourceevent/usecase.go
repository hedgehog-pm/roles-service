package resourceevent

import (
	"context"
	"strings"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	"github.com/hedgehog-pm/roles-service/internal/usecase/assignrole"
)

type Operation string

const (
	Create Operation = "create"
	Join   Operation = "join"
	Leave  Operation = "leave"
)

type Event struct {
	ID          string
	Operation   Operation
	Target      domain.Scope
	WorkspaceID int
	UserID      int
	ActorID     int
	RoleID      int
}

type Usecase struct {
	transactor  transactor
	templates   templates
	roles       roles
	resources   resources
	assignments assignments
	assign      *assignrole.Usecase
}

func New(transactor transactor, templates templates, roles roles, resources resources, assignments assignments, assign *assignrole.Usecase) *Usecase {
	return &Usecase{
		transactor: transactor, templates: templates, roles: roles, resources: resources,
		assignments: assignments, assign: assign,
	}
}

func (event Event) validate() error {
	switch {
	case event.Target.Type != domain.ScopeWorkspace && event.Target.Type != domain.ScopeProject:
		return domain.NewError(domain.CodeInvalidInput, "expected workspace or project")
	case event.UserID <= 0 || event.ActorID <= 0:
		return domain.NewError(domain.CodeInvalidInput, "invalid user or actor")
	case event.RoleID < 0 || event.RoleID != 0 && event.Operation != Join:
		return domain.NewError(domain.CodeInvalidInput, "only invitations may include a role")
	case event.Operation != Create && strings.TrimSpace(event.ID) == "":
		return domain.NewError(domain.CodeInvalidInput, "membership event ID is required")
	case event.Operation == Create && event.Target.Type == domain.ScopeProject && event.WorkspaceID <= 0:
		return domain.NewError(domain.CodeInvalidInput, "project parent is required")
	}

	return event.Target.Validate()
}

func (usecase *Usecase) Do(ctx context.Context, event Event) error {
	if err := event.validate(); err != nil {
		return err
	}

	return usecase.transactor.InTx(ctx, func(ctx context.Context) error {
		switch event.Operation {
		case Create:
			return usecase.create(ctx, event)
		case Join, Leave:
			return usecase.changeMembership(ctx, event)
		default:
			return domain.NewError(domain.CodeInvalidInput, "unknown resource operation")
		}
	})
}

func (usecase *Usecase) changeMembership(ctx context.Context, event Event) error {
	workspaceID, err := usecase.workspace(ctx, event)
	if err != nil {
		return err
	}

	fresh, err := usecase.assignments.RecordEvent(ctx, event.ID, string(event.Operation), event.Target, event.UserID, event.RoleID)
	if err != nil || !fresh {
		return err
	}

	if err := usecase.resources.LockWorkspace(ctx, workspaceID); err != nil {
		return err
	}

	if event.Operation == Leave {
		return usecase.assignments.RemoveMember(ctx, event.UserID, event.Target)
	}

	return usecase.join(ctx, event, workspaceID)
}

func (usecase *Usecase) workspace(ctx context.Context, event Event) (int, error) {
	workspaceID := event.Target.ID
	if event.Target.Type == domain.ScopeProject {
		parent, err := usecase.resources.ProjectWorkspace(ctx, event.Target.ID)
		if err != nil {
			return 0, err
		}

		workspaceID = parent
	}

	if event.WorkspaceID != 0 && event.WorkspaceID != workspaceID {
		return 0, domain.ErrConflict
	}

	return workspaceID, nil
}
