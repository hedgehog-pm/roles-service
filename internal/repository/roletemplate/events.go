package roletemplate

import (
	"context"
	"encoding/json"

	"github.com/stephenafamo/bob/types"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	rolesdb "github.com/hedgehog-pm/roles-service/internal/generated/bob/roletemplate"
	"github.com/hedgehog-pm/roles-service/internal/storage/postgres"
)

type templatePayload struct {
	TemplateID int                     `json:"template_id"`
	DefaultFor domain.RoleKind         `json:"default_for,omitempty"`
	ScopeType  domain.ScopeType        `json:"target_scope_type"`
	Version    int64                   `json:"version"`
	Codes      []domain.PermissionCode `json:"codes"`
}

func templateEvent(ctx context.Context, tx postgres.CommandExecutor, kind string, value *domain.RoleTemplate) error {
	payload, err := json.Marshal(templatePayload{
		TemplateID: value.ID, DefaultFor: value.DefaultFor, ScopeType: value.TargetScopeType,
		Version: value.Version, Codes: value.Permissions.Codes(),
	})
	if err != nil {
		return err
	}

	_, err = postgres.QueryExec(ctx, tx, rolesdb.InsertOutboxMessage([]rolesdb.InsertOutboxMessage_Rows{{
		EventType: kind, AggregateID: value.ID, Payload: types.NewJSON(json.RawMessage(payload)),
	}}))

	return postgres.MapError(err)
}
