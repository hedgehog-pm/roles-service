-- +goose Up
CREATE TABLE role_workspaces (
    id INT PRIMARY KEY CHECK (id > 0),
    initialized BOOLEAN NOT NULL DEFAULT true
);
CREATE TABLE role_projects (
    id INT PRIMARY KEY CHECK (id > 0),
    workspace_id INT NOT NULL REFERENCES role_workspaces(id),
    initialized BOOLEAN NOT NULL DEFAULT true
);

-- Старые назначения должны работать до обработки событий создания ресурсов.
INSERT INTO role_workspaces (id, initialized)
SELECT DISTINCT r.workspace_id, false
FROM roles r
JOIN role_assignments a ON a.role_id = r.id
WHERE r.workspace_id IS NOT NULL;

INSERT INTO role_projects (id, workspace_id, initialized)
SELECT DISTINCT a.target_id, r.workspace_id, false
FROM role_assignments a
JOIN roles r ON r.id = a.role_id
WHERE a.target_type = 'project';

-- Один role_id может действовать в разных проектах только своего workspace.
-- +goose StatementBegin
CREATE FUNCTION validate_assignment_target() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (SELECT FROM roles r WHERE r.id = NEW.role_id AND r.scope_type = NEW.target_type
        AND CASE NEW.target_type WHEN 'system' THEN NEW.target_id = 1
            WHEN 'workspace' THEN r.workspace_id = NEW.target_id
            WHEN 'project' THEN r.workspace_id = (SELECT workspace_id FROM role_projects WHERE id = NEW.target_id)
        END) THEN
        RAISE EXCEPTION 'Invalid role assignment target' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER assignment_target BEFORE INSERT OR UPDATE ON role_assignments
FOR EACH ROW EXECUTE FUNCTION validate_assignment_target();

-- Идентификатор вступления сохраняется и после выхода участника.
CREATE TABLE role_membership_events (
    event_id TEXT PRIMARY KEY CHECK (btrim(event_id) <> ''),
    operation TEXT NOT NULL,
    target_type TEXT NOT NULL,
    target_id INT NOT NULL,
    user_id INT NOT NULL,
    role_id INT NOT NULL
);
