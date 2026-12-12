package role

import (
	"context"
	"encoding/json"

	"github.com/stephenafamo/bob/types"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	rolesdb "github.com/hedgehog-pm/roles-service/internal/generated/bob/role"
	"github.com/hedgehog-pm/roles-service/internal/outbox"
	"github.com/hedgehog-pm/roles-service/internal/storage/postgres"
)

func rolePayload(role *domain.Role) outbox.Role {
	return outbox.Role{
		RoleID: role.ID, ScopeType: role.Permissions.ScopeType(), WorkspaceID: role.DefinedIn.WorkspaceID(),
		Kind: role.Kind, Version: role.Version, Codes: role.Permissions.Codes(),
	}
}

func roleEvent(ctx context.Context, tx postgres.CommandExecutor, kind string, payload outbox.Role) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	_, err = postgres.QueryExec(ctx, tx, rolesdb.InsertOutboxMessage([]rolesdb.InsertOutboxMessage_Rows{{
		EventType: kind, AggregateID: payload.RoleID, Payload: types.NewJSON(json.RawMessage(data)),
	}}))

	return err
}
