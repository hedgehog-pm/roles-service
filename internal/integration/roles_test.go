package integration_test

import (
	"bytes"
	"fmt"
	"strconv"
	"testing"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/common"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/projectroles"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/roletemplates"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/systemroles"
)

const projectRoles = "/workspaces/7/project-roles"

func TestSystemRole(t *testing.T) {
	f := setup(t)

	const body = `{"name":"Workspace creator","permission_codes":["system.workspace.create"]}`

	response := f.request(t, "POST", "/system/roles", body, 201)

	role := decode[systemroles.SystemRole](t, response)
	if role.ID <= 0 || role.Version != 1 || len(role.Permissions) != 1 || role.Permissions[0].Code != "system.workspace.create" {
		t.Fatalf("unexpected system role: %s", response)
	}

	for _, field := range []string{"system_id", "workspace_id", "scope_type", "kind", "template_id"} {
		if bytes.Contains(response, []byte(`"`+field+`"`)) {
			t.Fatalf("unexpected %s: %s", field, response)
		}
	}

	path := "/system/roles/" + strconv.Itoa(role.ID)
	assignment := path + "/assignments/8"
	initial := f.request(t, "PUT", assignment, "", 201)
	repeat := f.request(t, "PUT", assignment, "", 200)

	if !bytes.Equal(initial, repeat) {
		t.Fatalf("audit changed: %s vs %s", initial, repeat)
	}

	f.members(t, domain.System(), 8, role.ID)
	f.request(t, "DELETE", assignment, "", 204)
	f.request(t, "DELETE", assignment, "", 204)
	f.request(t, "DELETE", path+"?expected_version=1", "", 204)
	f.request(t, "GET", path, "", 404)
	checkCount(t, f.db, 2, `SELECT count(*) FROM outbox_messages
        WHERE event_type IN ('RoleAssigned','RoleRevoked') AND payload @> '{"target_type":"system","target_id":1}'`)
}

func TestRoleIndependentOfTemplate(t *testing.T) {
	f := setup(t)
	f.initialize(t)
	f.apply(t, create(workspace(7), 0, 1))

	template := decode[roletemplates.RoleTemplate](t, f.request(t, "POST", "/role-templates",
		`{"name":"QA","target_scope_type":"project","permission_codes":["project.issue.view","project.issue.edit"]}`, 201))
	if template.DefaultFor != nil || len(template.Permissions) != 2 {
		t.Fatalf("unexpected template %+v", template)
	}

	role := decode[projectroles.ProjectRole](t, f.request(t, "POST", projectRoles,
		`{"name":"QA","permission_codes":["project.issue.view","project.issue.create"]}`, 201))
	if role.Kind != "custom" || role.WorkspaceID != 7 {
		t.Fatalf("unexpected role %+v", role)
	}

	templatePath := "/role-templates/" + strconv.Itoa(template.ID)
	f.request(t, "PUT", templatePath, `{"name":"QA lead","permission_codes":["project.edit"],"expected_version":1}`, 200)
	f.request(t, "DELETE", templatePath+"?expected_version=1", "", 409)
	f.request(t, "DELETE", templatePath+"?expected_version=2", "", 204)

	rolePath := projectRoles + "/" + strconv.Itoa(role.ID)
	stored := decode[projectroles.ProjectRole](t, f.request(t, "GET", rolePath, "", 200))

	if stored.Version != 1 || len(stored.Permissions) != 2 || stored.Permissions[0].Code != "project.issue.create" || stored.Permissions[1].Code != "project.issue.view" {
		t.Fatalf("template changed the role: %+v", stored)
	}

	const update = `{"name":"Reviewer","permission_codes":["project.board.view"],"expected_version":1}`

	saved := decode[projectroles.ProjectRole](t, f.request(t, "PUT", rolePath, update, 200))
	if saved.Version != 2 || saved.Kind != "custom" || saved.WorkspaceID != 7 {
		t.Fatalf("bad update: %+v", saved)
	}

	f.request(t, "PUT", rolePath, update, 409)
	f.request(t, "DELETE", rolePath+"?expected_version=1", "", 409)
	f.request(t, "GET", "/workspaces/7/roles/"+strconv.Itoa(role.ID), "", 404)
	f.request(t, "GET", "/workspaces/9/project-roles/"+strconv.Itoa(role.ID), "", 404)
	f.request(t, "PUT", rolePath, `{"name":"Reviewer","permission_codes":["project.board.view"],"expected_version":2}`, 200)
	checkCount(t, f.db, 1, "SELECT count(*) FROM outbox_messages WHERE event_type='RoleUpdated' AND aggregate_id=$1", role.ID)
	f.request(t, "DELETE", rolePath+"?expected_version=2", "", 204)
}

func TestProtectedAndInvalidInput(t *testing.T) {
	f := setup(t)
	f.initialize(t)
	f.apply(t, create(workspace(7), 0, 1), create(project(42), 7, 1))

	builtin := f.builtin(t, 7, domain.ProjectParticipant)
	id := strconv.Itoa(builtin.ID)
	f.request(t, "DELETE", projectRoles+"/"+id+"?expected_version=1", "", 403)

	manual := "/projects/42/roles/" + id + "/assignments/1"
	f.request(t, "PUT", manual, "", 403)
	f.request(t, "DELETE", manual, "", 403)

	defaults := decode[roletemplates.TemplatePage](t, f.request(t, "GET", "/role-templates?target_scope_type=project", "", 200))
	if defaults.Total != 2 || len(defaults.Items) != 2 {
		t.Fatalf("unexpected defaults: %+v", defaults)
	}

	for _, template := range defaults.Items {
		f.request(t, "DELETE", fmt.Sprintf("/role-templates/%d?expected_version=1", template.ID), "", 403)
	}

	for _, field := range []string{`"template_id":1`, `"builtin_key":"project_owner"`, `"kind":"project_owner"`, `"workspace_id":9`, `"scope_type":"project"`} {
		body := `{"name":"QA","permission_codes":["project.view"],` + field + "}"
		f.request(t, "POST", projectRoles, body, 400)
	}

	f.request(t, "POST", "/system/roles", `{"name":"Admin","permission_codes":["system.role.view"],"system_id":1}`, 400)
	f.request(t, "POST", "/role-templates", `{"name":"QA","permission_codes":["project.view"],"target_scope_type":"project","default_for":"project_owner"}`, 400)

	for _, codes := range []string{
		`[]`, `["project.view","project.view"]`, `["workspace.view"]`, `["unknown"]`,
		`["project.role.create"]`, `["project.role.edit"]`, `["project.role.delete"]`,
	} {
		f.request(t, "POST", projectRoles, `{"name":"QA","permission_codes":`+codes+"}", 400)
		f.request(t, "POST", "/role-templates", `{"name":"QA","target_scope_type":"project","permission_codes":`+codes+"}", 400)
	}

	checkCount(t, f.db, 4, "SELECT count(*) FROM roles")
	checkCount(t, f.db, 4, "SELECT count(*) FROM role_templates")

	catalog := decode[[]common.CatalogPermission](t, f.request(t, "GET", "/permissions?scope_type=project", "", 200))
	if len(catalog) == 0 {
		t.Fatal("expected project permissions")
	}

	for _, p := range catalog {
		if p.ScopeType != "project" || p.Code == "project.role.create" || p.Code == "project.role.edit" || p.Code == "project.role.delete" {
			t.Fatalf("unexpected permission: %+v", p)
		}
	}
}

func TestProjectRolePageRespectsWorkspaceAndFilters(t *testing.T) {
	f := setup(t)
	f.initialize(t)
	f.apply(t, create(workspace(7), 0, 1), create(workspace(9), 0, 1))

	for _, name := range []string{"QA Beta", "QA Alpha", "Support"} {
		f.request(t, "POST", projectRoles, fmt.Sprintf(`{"name":%q,"permission_codes":["project.issue.view"]}`, name), 201)
	}

	f.request(t, "POST", projectRoles, `{"name":"QA Edit","permission_codes":["project.issue.edit"]}`, 201)
	f.request(t, "POST", "/workspaces/9/project-roles", `{"name":"QA Other","permission_codes":["project.issue.view"]}`, 201)

	path := projectRoles + "?search=qa&permission_code=project.issue.view&sort=name&direction=asc&limit=2&offset=1"

	page := decode[projectroles.ProjectRolePage](t, f.request(t, "GET", path, "", 200))
	if page.Total != 2 || len(page.Items) != 1 || page.Items[0].Name != "QA Beta" || page.Items[0].WorkspaceID != 7 {
		t.Fatalf("unexpected filtered page: %+v", page)
	}
}
