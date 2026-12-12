-- InsertAssignment
INSERT INTO role_assignments (role_id, user_id, assigned_by, assigned_at, target_type, target_id)
VALUES ($1, $2, $3, $4, $5, $6) /* Rows */ ON CONFLICT DO NOTHING;

-- DeleteAssignments
DELETE FROM role_assignments a USING roles r
WHERE r.id = a.role_id AND a.user_id = $1
    AND ($2::int /* RoleID */ = 0 OR a.role_id = $2)
    AND (
        (a.target_type = $3::text /* TargetType */ AND a.target_id = $4::int /* TargetID */)
        OR (NULLIF($2::int /* RoleID */, 0) IS NULL AND $3::text /* TargetType */ = 'workspace' AND a.target_type = 'project' AND a.target_id IN (
            SELECT id FROM role_projects WHERE workspace_id = $4
        ))
    )
RETURNING a.role_id, a.target_type, a.target_id, r.kind,
    (a.target_type = 'project' AND NOT EXISTS (
        SELECT FROM role_assignments other
        WHERE other.role_id = a.role_id AND other.target_type = 'project'
            AND other.target_id = a.target_id AND other.user_id <> a.user_id
    ))::boolean AS delete_project_assignment;

-- InsertOutboxMessage
INSERT INTO outbox_messages (event_type, aggregate_id, payload, spicedb_batch)
VALUES ($1, $2, $3, txid_current()) /* Rows */;

-- GetAssignment
SELECT * FROM role_assignments
WHERE role_id = $1 AND user_id = $2 AND target_type = $3 AND target_id = $4;

-- CountAssignments
SELECT count(*) FROM role_assignments a
WHERE ($1::int /* RoleID */ = 0 OR a.role_id = $1) AND ($2::int /* UserID */ = 0 OR a.user_id = $2)
    AND a.target_type = $3 AND a.target_id = $4;

-- PageAssignments
SELECT a.*, r.name AS role_name, COALESCE(r.workspace_id,0)::int AS workspace_id
FROM role_assignments a JOIN roles r ON r.id = a.role_id
WHERE ($1::int /* RoleID */ = 0 OR a.role_id = $1) AND ($2::int /* UserID */ = 0 OR a.user_id = $2)
    AND a.target_type = $3 AND a.target_id = $4
ORDER BY a.role_id, a.user_id
LIMIT $5::int /* Limit */ OFFSET $6::int /* Offset */;

-- IsMember
SELECT EXISTS (
    SELECT FROM role_assignments a JOIN roles r ON r.id = a.role_id
    WHERE a.user_id = $1 AND a.target_type = $2 AND a.target_id = $3 AND r.kind = $4
)::boolean AS member;

-- RegisterWorkspace
INSERT INTO role_workspaces (id) VALUES ($1) /* Rows */ ON CONFLICT (id)
DO UPDATE SET initialized = true WHERE NOT role_workspaces.initialized;

-- LockWorkspace
SELECT id FROM role_workspaces WHERE id = $1 FOR UPDATE;

-- RegisterProject
INSERT INTO role_projects (id, workspace_id) VALUES ($1, $2) /* Rows */ ON CONFLICT (id)
DO UPDATE SET initialized = true
WHERE NOT role_projects.initialized AND role_projects.workspace_id = EXCLUDED.workspace_id;

-- ProjectWorkspace
SELECT workspace_id FROM role_projects WHERE id = $1;

-- RecordEvent
INSERT INTO role_membership_events (event_id, operation, target_type, target_id, user_id, role_id)
VALUES ($1, $2, $3, $4, $5, $6) /* Rows */ ON CONFLICT DO NOTHING;

-- GetEvent
SELECT * FROM role_membership_events WHERE event_id = $1;
