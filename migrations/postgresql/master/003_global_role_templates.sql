-- +goose Up
ALTER TABLE role_templates DROP COLUMN system_id;
CREATE INDEX templates_scope ON role_templates(target_scope_type,id);
