-- +goose Up
-- Все существующие роли созданы пользователями. Для новых ролей kind задаёт сервис.
ALTER TABLE roles ADD COLUMN kind TEXT NOT NULL DEFAULT 'custom';
ALTER TABLE roles ALTER COLUMN kind DROP DEFAULT,
    ADD CONSTRAINT roles_kind CHECK (
        kind = 'custom' OR (scope_type IN ('workspace', 'project')
        AND kind IN (scope_type || '_owner', scope_type || '_participant'))
    );
CREATE UNIQUE INDEX roles_builtin_kind ON roles (workspace_id, kind) WHERE kind <> 'custom';

ALTER TABLE role_templates ADD COLUMN default_for TEXT UNIQUE,
    ADD CHECK (default_for IS NULL OR (target_scope_type IN ('workspace','project') AND
        default_for IN (target_scope_type || '_owner', target_scope_type || '_participant')));

-- +goose StatementBegin
CREATE FUNCTION reject_role_identity_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'Immutable role identity' USING ERRCODE = '23514';
END $$;
-- +goose StatementEnd
CREATE TRIGGER role_identity BEFORE UPDATE OF workspace_id, scope_type, kind ON roles
FOR EACH ROW EXECUTE FUNCTION reject_role_identity_change();
CREATE TRIGGER template_identity BEFORE UPDATE OF target_scope_type, default_for ON role_templates
FOR EACH ROW EXECUTE FUNCTION reject_role_identity_change();
CREATE TRIGGER protect_builtin BEFORE DELETE ON roles FOR EACH ROW WHEN (OLD.kind <> 'custom')
EXECUTE FUNCTION reject_role_identity_change();
CREATE TRIGGER protect_default BEFORE DELETE ON role_templates FOR EACH ROW WHEN (OLD.default_for IS NOT NULL)
EXECUTE FUNCTION reject_role_identity_change();
