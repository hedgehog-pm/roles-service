-- +goose Up
-- Устаревшие коды не заменяем более широкими правами manage_all или edit.
DELETE FROM role_permissions WHERE permission_code IN (
    'project.role.create', 'project.role.edit', 'project.role.delete',
    'workspace.project.view', 'project.issue.change_status',
    'project.issue.change_deadline', 'project.issue.change_title_description'
);
DELETE FROM template_permissions WHERE permission_code IN (
    'project.role.create', 'project.role.edit', 'project.role.delete',
    'workspace.project.view', 'project.issue.change_status',
    'project.issue.change_deadline', 'project.issue.change_title_description'
);

-- Если роль или шаблон остались без прав, откатываем миграцию до сверки.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM roles r WHERE NOT EXISTS (SELECT FROM role_permissions WHERE role_id = r.id))
        OR EXISTS (SELECT FROM role_templates t WHERE NOT EXISTS (SELECT FROM template_permissions WHERE template_id = t.id)) THEN
        RAISE EXCEPTION 'Resolve empty permission sets before updating the permission catalog';
    END IF;
END $$;
-- +goose StatementEnd
ALTER TABLE role_permissions ADD CHECK (permission_code NOT IN (
    'project.role.create', 'project.role.edit', 'project.role.delete',
    'workspace.project.view', 'project.issue.change_status',
    'project.issue.change_deadline', 'project.issue.change_title_description'
));
ALTER TABLE template_permissions ADD CHECK (permission_code NOT IN (
    'project.role.create', 'project.role.edit', 'project.role.delete',
    'workspace.project.view', 'project.issue.change_status',
    'project.issue.change_deadline', 'project.issue.change_title_description'
));
