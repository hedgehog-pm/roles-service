package integration_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pressly/goose/v3"
)

func legacyDatabase(t *testing.T, mapping string) (*pgxpool.Pool, *goose.Provider) {
	t.Helper()

	db, migrations := database(t, mapping)
	if _, err := migrations.UpTo(t.Context(), 2); err != nil {
		t.Fatal(err)
	}

	_, err := db.Exec(t.Context(), `INSERT INTO roles (name, scope_type, scope_id, version, created_by, created_at, updated_at) VALUES
        ('System', 'system', 1, 3, 11, now(), now()),
        ('Workspace', 'workspace', 7, 3, 11, now(), now()),
        ('Project', 'project', 42, 3, 11, now(), now());
        INSERT INTO role_permissions VALUES (1,'system.role.view'), (2,'workspace.view'), (3,'project.view'), (3,'project.role.edit');
        INSERT INTO role_templates (system_id, name, target_scope_type, version, created_by, created_at, updated_at)
        VALUES (1, 'Project', 'project', 1, 11, now(), now());
        INSERT INTO template_permissions VALUES (1,'project.view'), (1,'project.role.create'), (1,'project.issue.change_status');
        INSERT INTO role_assignments SELECT id,8,11,'2026-01-01T12:00:00Z' FROM roles;`)
	if err != nil {
		t.Fatal(err)
	}

	return db, migrations
}

func TestMigrateAssignments(t *testing.T) {
	db, migrations := legacyDatabase(t, `{"42":7}`)
	if _, err := migrations.Up(t.Context()); err != nil {
		t.Fatal(err)
	}

	checkCount(t, db, 3, `SELECT count(*) FROM role_assignments a JOIN roles r ON r.id=a.role_id
        WHERE user_id=8 AND assigned_by=11 AND assigned_at='2026-01-01T12:00:00Z'
        AND r.version=3 AND r.created_by=11 AND r.scope_type=a.target_type
        AND (a.role_id,a.target_type,a.target_id) IN ((1,'system',1),(2,'workspace',7),(3,'project',42))`)
	checkCount(t, db, 1, "SELECT count(*) FROM role_permissions WHERE role_id=3 AND permission_code='project.view'")
	checkCount(t, db, 3, "SELECT count(*) FROM role_permissions")
	checkCount(t, db, 1, "SELECT count(*) FROM template_permissions")
	checkCount(t, db, 1, "SELECT count(*) FROM template_permissions WHERE template_id=1 AND permission_code='project.view'")
	checkCount(t, db, 1, "SELECT count(*) FROM role_projects WHERE id=42 AND workspace_id=7")

	f := newFixture(t, db)
	f.request(t, "GET", "/projects/42/roles/3/assignments", "", 200)
	f.members(t, project(42), 8, 3)

	f.initialize(t)
	f.apply(t, create(workspace(7), 0, 1), create(project(42), 7, 1))
	f.members(t, project(42), 8, 3)
	checkCount(t, db, 4, "SELECT count(*) FROM roles WHERE kind <> 'custom'")
	checkCount(t, db, 4, "SELECT count(*) FROM role_assignments WHERE user_id=1")
}

func TestMigrationPreservesUnresolvedAssignments(t *testing.T) {
	db, migrations := legacyDatabase(t, "")
	if _, err := migrations.Up(t.Context()); err == nil {
		t.Fatal("accepted a project without a verified workspace")
	}

	checkCount(t, db, 1, "SELECT count(*) FROM roles WHERE id=3 AND scope_id=42")
	checkCount(t, db, 3, "SELECT count(*) FROM role_assignments")
	checkCount(t, db, 4, "SELECT count(*) FROM role_permissions")
}

func TestMigrationPreservesLastObsoletePermission(t *testing.T) {
	db, migrations := legacyDatabase(t, `{"42":7}`)
	if _, err := db.Exec(t.Context(), "DELETE FROM role_permissions WHERE permission_code='project.view'"); err != nil {
		t.Fatal(err)
	}

	if _, err := migrations.Up(t.Context()); err == nil {
		t.Fatal("accepted an empty role")
	}

	checkCount(t, db, 1, "SELECT count(*) FROM role_permissions WHERE role_id=3 AND permission_code='project.role.edit'")
	checkCount(t, db, 3, "SELECT count(*) FROM template_permissions")
	checkCount(t, db, 3, "SELECT count(*) FROM role_assignments")
}
