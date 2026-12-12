package integration_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/hedgehog-pm/roles-service/internal/domain"
)

func (f *fixture) builtin(t *testing.T, w int, kind domain.RoleKind) *domain.Role {
	t.Helper()

	value, err := f.roles.Builtin(t.Context(), w, kind)
	if err != nil {
		t.Fatal(err)
	}

	return value
}

func (f *fixture) members(t *testing.T, target domain.Scope, user int, want ...int) {
	t.Helper()

	var roles []int

	err := f.db.QueryRow(t.Context(), `SELECT ARRAY(SELECT role_id FROM role_assignments
        WHERE target_type=$1 AND target_id=$2 AND user_id=$3 ORDER BY role_id)`, target.Type, target.ID, user).Scan(&roles)
	if err != nil {
		t.Fatal(err)
	}

	slices.Sort(want)

	if !slices.Equal(roles, want) {
		t.Fatalf("user %d in %+v: got %v, want %v", user, target, roles, want)
	}
}

func TestInitialization(t *testing.T) {
	f := setup(t)
	w := create(workspace(7), 0, 1)

	if err := f.events.Do(t.Context(), w); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing defaults: %v", err)
	}

	checkCount(t, f.db, 0, "SELECT count(*) FROM role_workspaces")

	f.initialize(t)
	f.initialize(t)
	checkCount(t, f.db, 4, "SELECT count(DISTINCT default_for) FROM role_templates")

	f.apply(t, w, w)
	checkCount(t, f.db, 4, "SELECT count(*) FROM roles")
	f.members(t, workspace(7), 1, f.builtin(t, 7, domain.WorkspaceParticipant).ID, f.builtin(t, 7, domain.WorkspaceOwner).ID)
	checkCount(t, f.db, 2, "SELECT count(*) FROM role_assignments")
	checkCount(t, f.db, 10, "SELECT count(*) FROM outbox_messages")

	local := f.builtin(t, 7, domain.ProjectParticipant)
	path := fmt.Sprintf("/workspaces/7/project-roles/%d", local.ID)
	f.request(t, "PUT", path, `{"name":"Renamed","permission_codes":["project.board.view"],"expected_version":1}`, 200)

	var template int
	if err := f.db.QueryRow(t.Context(), "SELECT id FROM role_templates WHERE default_for='project_participant'").Scan(&template); err != nil {
		t.Fatal(err)
	}

	f.request(t, "PUT", fmt.Sprintf("/role-templates/%d", template), `{"name":"New default","permission_codes":["project.file.view"],"expected_version":1}`, 200)
	f.initialize(t)

	a := create(project(42), 7, 8)
	f.apply(t, w, a, a, create(project(43), 7, 1), create(workspace(9), 0, 1))
	f.members(t, workspace(7), 8, f.builtin(t, 7, domain.WorkspaceParticipant).ID)
	f.members(t, project(42), 8, local.ID, f.builtin(t, 7, domain.ProjectOwner).ID)
	f.members(t, project(43), 1, local.ID, f.builtin(t, 7, domain.ProjectOwner).ID)

	old := f.builtin(t, 7, domain.ProjectParticipant)
	fresh := f.builtin(t, 9, domain.ProjectParticipant)

	if old.ID != local.ID || old.Name != "Renamed" || !slices.Equal(old.Permissions.Codes(), []domain.PermissionCode{domain.ProjectBoardView}) ||
		fresh.ID == old.ID || !slices.Equal(fresh.Permissions.Codes(), []domain.PermissionCode{domain.ProjectFileView}) {
		t.Fatalf("local %+v, fresh %+v", old, fresh)
	}

	checkCount(t, f.db, 8, "SELECT count(*) FROM roles")

	if err := f.events.Do(t.Context(), create(project(42), 9, 1)); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("project parent changed: %v", err)
	}

	f.members(t, project(42), 1)
}
