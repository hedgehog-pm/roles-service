package integration_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/projectroles"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/roleassignments"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/systemroles"
)

func TestProjectAssignments(t *testing.T) {
	f := setup(t)
	f.initialize(t)
	f.apply(t, create(workspace(7), 0, 1), create(project(42), 7, 1), create(project(43), 7, 1),
		create(workspace(9), 0, 1), create(project(99), 9, 1))

	role := decode[projectroles.ProjectRole](t, f.request(t, "POST", projectRoles,
		`{"name":"QA","permission_codes":["project.issue.view"]}`, 201))

	a := fmt.Sprintf("/projects/42/roles/%d/assignments", role.ID)
	b := fmt.Sprintf("/projects/43/roles/%d/assignments", role.ID)

	f.request(t, "PUT", a+"/8", "", 400)
	f.request(t, "PUT", fmt.Sprintf("/projects/99/roles/%d/assignments/1", role.ID), "", 400)

	invalid := join("bad", project(99), 8, role.ID)
	if err := f.events.Do(t.Context(), invalid); err == nil {
		t.Fatal("accepted an invitation with a role from another workspace")
	}

	f.members(t, workspace(9), 8)
	f.members(t, project(99), 8)
	checkCount(t, f.db, 0, "SELECT count(*) FROM role_membership_events WHERE event_id='bad'")
	checkCount(t, f.db, 0, `SELECT count(*) FROM outbox_messages WHERE payload->>'user_id'='8'`)

	invitation := join("a", project(42), 8, role.ID)
	f.apply(t, invitation, invitation, join("b", project(43), 8, 0))
	f.request(t, "PUT", a+"/8", "", 200)
	f.request(t, "PUT", b+"/8", "", 201)
	f.request(t, "PUT", b+"/8", "", 200)
	f.request(t, "PUT", fmt.Sprintf("%s/%d", projectRoles, role.ID),
		`{"name":"Reviewer","permission_codes":["project.issue.edit"],"expected_version":1}`, 200)

	for _, id := range []int{42, 43} {
		path := fmt.Sprintf("/projects/%d/participants/8/role-assignments?limit=2&offset=1", id)

		page := decode[roleassignments.UserRoleAssignmentPage](t, f.request(t, "GET", path, "", 200))
		if page.Total != 2 || len(page.Items) != 1 || page.Items[0].RoleName != "Reviewer" || page.Items[0].TargetID != id || page.Items[0].RoleID != role.ID {
			t.Fatalf("incorrect assignments in project %d: %+v", id, page)
		}
	}

	f.request(t, "DELETE", a+"/8", "", 204)
	f.request(t, "DELETE", a+"/8", "", 204)
	f.apply(t, invitation)

	empty := decode[roleassignments.AssignmentPage](t, f.request(t, "GET", a, "", 200))
	other := decode[roleassignments.AssignmentPage](t, f.request(t, "GET", b, "", 200))

	if empty.Total != 0 || len(empty.Items) != 0 || other.Total != 1 || len(other.Items) != 1 || other.Items[0].UserID != 8 {
		t.Fatalf("unexpected recipients: A=%+v B=%+v", empty, other)
	}

	checkCount(t, f.db, 2, `SELECT count(DISTINCT payload->>'target_id') FROM outbox_messages WHERE event_type='RoleAssigned'
        AND aggregate_id=$1 AND payload @> '{"target_type":"project","user_id":8}'`, role.ID)
	checkCount(t, f.db, 1, `SELECT count(*) FROM outbox_messages WHERE event_type='RoleRevoked' AND aggregate_id=$1
        AND payload @> '{"target_type":"project","target_id":42,"user_id":8}'`, role.ID)

	f.apply(t, leave("exit", workspace(7), 8), invitation)
	checkCount(t, f.db, 0, "SELECT count(*) FROM role_assignments WHERE user_id=8")

	f.apply(t, join("new", project(43), 8, 0))
	f.members(t, project(43), 8, f.builtin(t, 7, domain.ProjectParticipant).ID)
}

func TestConcurrentAssignment(t *testing.T) {
	f := setup(t)
	f.initialize(t)
	f.apply(t, create(workspace(7), 0, 1), create(project(42), 7, 1), join("join", project(42), 8, 0))

	role := decode[projectroles.ProjectRole](t, f.request(t, "POST", projectRoles,
		`{"name":"QA","permission_codes":["project.issue.view"]}`, 201))

	var wg sync.WaitGroup

	start := make(chan struct{})
	results := make([]bool, 8)
	errs := make([]error, len(results))

	for i := range results {
		wg.Go(func() {
			<-start

			result, err := f.assign.Do(t.Context(), 1, role.ID, 8, project(42))
			results[i], errs[i] = result.Created, err
		})
	}

	close(start)
	wg.Wait()

	created := 0

	for i, err := range errs {
		if err != nil {
			t.Fatal(err)
		}

		if results[i] {
			created++
		}
	}

	if created != 1 {
		t.Fatalf("created %d assignments, want 1", created)
	}

	checkCount(t, f.db, 1, "SELECT count(*) FROM role_assignments WHERE role_id=$1", role.ID)
	checkCount(t, f.db, 1, "SELECT count(*) FROM outbox_messages WHERE event_type='RoleAssigned' AND aggregate_id=$1", role.ID)
}

func TestConcurrentSystemGrantAndRevoke(t *testing.T) {
	f := setup(t)
	role := decode[systemroles.SystemRole](t, f.request(t, "POST", "/system/roles", `{"name":"QA","permission_codes":["system.workspace.create"]}`, 201))
	path := fmt.Sprintf("/system/roles/%d/assignments/8", role.ID)
	f.request(t, "PUT", path, "", 201)

	var wg sync.WaitGroup

	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		wg.Go(func() {
			for range 12 {
				req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
				rec := httptest.NewRecorder()
				f.server.ServeHTTP(rec, req)

				if method == http.MethodPut && rec.Code != 200 && rec.Code != 201 || method == http.MethodDelete && rec.Code != 204 {
					t.Errorf("%s: %d %s", method, rec.Code, rec.Body)
					return
				}
			}
		})
	}

	wg.Wait()
	f.request(t, "DELETE", path, "", 204)
	checkCount(t, f.db, 0, "SELECT count(*) FROM role_assignments WHERE role_id=$1", role.ID)

	var events []string

	err := f.db.QueryRow(t.Context(), `SELECT array_agg(event_type ORDER BY id) FROM outbox_messages
		WHERE aggregate_id=$1 AND event_type IN ('RoleAssigned','RoleRevoked')`, role.ID).Scan(&events)
	if err != nil {
		t.Fatal(err)
	}

	if len(events) == 0 || len(events)%2 != 0 {
		t.Fatalf("unbalanced events: %v", events)
	}

	for i := 0; i < len(events); i += 2 {
		if events[i] != "RoleAssigned" || events[i+1] != "RoleRevoked" {
			t.Fatalf("out-of-order events: %v", events)
		}
	}
}
