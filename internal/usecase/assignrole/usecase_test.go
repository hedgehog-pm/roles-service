package assignrole

import (
	"context"
	"errors"
	"testing"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	"github.com/hedgehog-pm/roles-service/internal/usecase/assignmenttarget"
)

func TestProjectAssignmentChecksMembershipBeforeWriting(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name            string
		projectID       int
		workspaceID     int
		projectMember   bool
		workspaceMember bool
		wantField       string
	}{
		{name: "valid", projectID: 12, workspaceID: 7, projectMember: true, workspaceMember: true},
		{name: "missing project", wantField: "project_id"},
		{name: "other workspace", projectID: 12, workspaceID: 8, projectMember: true, workspaceMember: true, wantField: "project_id"},
		{name: "missing project membership", workspaceMember: true, projectID: 12, workspaceID: 7, wantField: "user_id"},
		{name: "missing workspace membership", projectMember: true, projectID: 12, workspaceID: 7, wantField: "user_id"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			store := &assignmentStore{workspaceID: test.workspaceID, projectMember: test.projectMember, workspaceMember: test.workspaceMember}
			usecase := New(store, store, assignmenttarget.New(store, store))

			var target domain.Scope
			if test.projectID != 0 {
				target = domain.Scope{Type: domain.ScopeProject, ID: test.projectID}
			}

			result, err := usecase.Do(t.Context(), 1, 2, 3, target)

			if test.wantField != "" {
				var problem *domain.Error
				if !errors.As(err, &problem) || problem.Field != test.wantField || store.writes != 0 {
					t.Fatalf("expected %s error without writes, got %v, writes %d", test.wantField, err, store.writes)
				}

				return
			}

			if err != nil || !result.Created || result.Assignment.Target().ProjectID() != test.projectID || store.writes != 1 {
				t.Fatalf("expected assignment in project %d, got %+v, error %v, writes %d", test.projectID, result, err, store.writes)
			}
		})
	}
}

type assignmentStore struct {
	workspaceID     int
	projectMember   bool
	workspaceMember bool
	writes          int
}

func (s *assignmentStore) Get(_ context.Context, id int) (*domain.Role, error) {
	catalog, err := domain.NewPermissionCatalog()
	if err != nil {
		return nil, err
	}

	permissions, err := catalog.NewSet(domain.ScopeProject, []domain.PermissionCode{domain.ProjectView})

	return &domain.Role{ID: id, Kind: domain.CustomRole, DefinedIn: domain.Scope{Type: domain.ScopeWorkspace, ID: 7}, Permissions: permissions}, err
}

func (s *assignmentStore) GetForUpdate(ctx context.Context, id int) (*domain.Role, error) {
	return s.Get(ctx, id)
}

func (s *assignmentStore) ProjectWorkspace(_ context.Context, _ int) (int, error) {
	return s.workspaceID, nil
}

func (s *assignmentStore) LockWorkspace(_ context.Context, _ int) error { return nil }

func (s *assignmentStore) IsMember(_ context.Context, _ int, target domain.Scope, kind domain.RoleKind) (bool, error) {
	switch target {
	case domain.Scope{Type: domain.ScopeProject, ID: 12}:
		return kind == domain.ProjectParticipant && s.projectMember, nil
	case domain.Scope{Type: domain.ScopeWorkspace, ID: 7}:
		return kind == domain.WorkspaceParticipant && s.workspaceMember, nil
	default:
		return false, errors.New("unexpected membership target")
	}
}

func (s *assignmentStore) InTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func (s *assignmentStore) Ensure(_ context.Context, assignment domain.RoleAssignment, _ *domain.Role) (Result, error) {
	s.writes++

	return Result{Assignment: assignment, Created: true}, nil
}
