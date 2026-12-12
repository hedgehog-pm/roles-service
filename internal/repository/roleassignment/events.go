package roleassignment

import (
	"context"
	"encoding/json"

	"github.com/stephenafamo/bob/types"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	rolesdb "github.com/hedgehog-pm/roles-service/internal/generated/bob/roleassignment"
	"github.com/hedgehog-pm/roles-service/internal/outbox"
	"github.com/hedgehog-pm/roles-service/internal/storage/postgres"
)

func assignmentPayload(roleID, userID int, target domain.Scope) outbox.Assignment {
	return outbox.Assignment{
		RoleID: roleID, UserID: userID, TargetType: target.Type, TargetID: target.ID, ProjectID: target.ProjectID(),
	}
}

func event(ctx context.Context, tx postgres.CommandExecutor, kind string, roleID int, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	_, err = postgres.QueryExec(ctx, tx, rolesdb.InsertOutboxMessage([]rolesdb.InsertOutboxMessage_Rows{{
		EventType: kind, AggregateID: roleID, Payload: types.NewJSON(json.RawMessage(data)),
	}}))

	return postgres.MapError(err)
}
