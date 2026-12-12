-- +goose Up
ALTER TABLE roles ADD COLUMN workspace_id INT;

-- Для старых проектных ролей нужна карта project_id и workspace_id из сервиса проектов.
UPDATE roles SET workspace_id = scope_id WHERE scope_type = 'workspace';
UPDATE roles
SET workspace_id = (NULLIF(current_setting('roles.project_workspaces', true), '')::jsonb ->> scope_id::text)::int
WHERE scope_type = 'project';

ALTER TABLE roles ADD CONSTRAINT roles_workspace_scope CHECK (
    (scope_type = 'system' AND workspace_id IS NULL)
    OR (scope_type IN ('workspace', 'project') AND workspace_id IS NOT NULL AND workspace_id > 0)
);

-- До удаления scope_id переносим цель в каждое назначение. У system одна цель с id 1.
ALTER TABLE role_assignments ADD COLUMN target_type TEXT, ADD COLUMN target_id INT;
UPDATE role_assignments a
SET target_type = r.scope_type,
    target_id = CASE WHEN r.scope_type = 'system' THEN 1 ELSE r.scope_id END
FROM roles r WHERE r.id = a.role_id;
ALTER TABLE role_assignments DROP CONSTRAINT role_assignments_pkey,
    ADD PRIMARY KEY (role_id, user_id, target_type, target_id),
    ADD CHECK (target_id > 0);

ALTER TABLE roles DROP COLUMN scope_id;
CREATE INDEX roles_scope ON roles(scope_type,workspace_id,id);
