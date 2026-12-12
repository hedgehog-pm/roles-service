package spicedb

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	"google.golang.org/grpc"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	"github.com/hedgehog-pm/roles-service/internal/outbox"
)

type recorder struct {
	writes []*v1.WriteRelationshipsRequest
}

func (client *recorder) WriteRelationships(_ context.Context, request *v1.WriteRelationshipsRequest, _ ...grpc.CallOption) (*v1.WriteRelationshipsResponse, error) {
	client.writes = append(client.writes, request)

	return &v1.WriteRelationshipsResponse{}, nil
}

func TestDeleteRoleSharedByTwoUsers(t *testing.T) {
	client := &recorder{}
	writer := NewWriter(client)

	removed := outbox.Message{ID: 1, Type: outbox.RoleDeleted, Payload: json.RawMessage(`{
        "role_id":17,"scope_type":"project","workspace_id":7,"codes":["project.view"],
        "project_ids":[42],
        "assignments":[{"target_id":42,"user_id":8},{"target_id":42,"user_id":9}]
    }`)}
	if err := writer.Write(t.Context(), []outbox.Message{removed}); err != nil {
		t.Fatal(err)
	}

	if len(client.writes) != 1 {
		t.Fatalf("expected a single request, got %d", len(client.writes))
	}

	want := map[string]bool{
		"workspace:7": true, "enabled_view:*": true,
		"role_assignment:42_17": true, "role:17": true,
		"assigned_user:8": true, "assigned_user:9": true,
	}

	for _, change := range client.writes[0].Updates {
		rel := change.Relationship

		key := rel.Relation + ":" + rel.Subject.Object.ObjectId
		if change.Operation != remove || !want[key] {
			t.Fatalf("unexpected or duplicate change: %v", change)
		}

		delete(want, key)
	}

	if len(want) != 0 {
		t.Fatalf("missing deletions: %v", want)
	}
}

func TestPermissionRelations(t *testing.T) {
	catalog, err := domain.NewPermissionCatalog()
	if err != nil {
		t.Fatal(err)
	}

	for scope, prefix := range map[domain.ScopeType]string{domain.ScopeSystem: "grant_", domain.ScopeWorkspace: "grant_", domain.ScopeProject: "enabled_"} {
		permissions := catalog.List(scope)
		if len(permissions) != len(permissionRelations[scope]) {
			t.Fatalf("unexpected relation count for %s", scope)
		}

		for _, permission := range permissions {
			code := strings.TrimPrefix(string(permission.Code), string(scope)+".")
			want := prefix + strings.ReplaceAll(code, ".", "_")

			if got := permissionRelations[scope][permission.Code]; got != want {
				t.Errorf("%s: got %q, want %q", permission.Code, got, want)
			}
		}
	}
}

func TestInvalidPermissionStopsBatch(t *testing.T) {
	client := &recorder{}
	writer := NewWriter(client)

	messages := []outbox.Message{
		{Type: outbox.RoleAssigned, Payload: json.RawMessage(`{"role_id":17,"target_type":"system","target_id":1,"user_id":8}`)},
		{Type: outbox.RoleCreated, Payload: json.RawMessage(`{"role_id":18,"scope_type":"system","codes":["project.view"]}`)},
	}
	if err := writer.Write(t.Context(), messages); err == nil || len(client.writes) != 0 {
		t.Fatalf("invalid batch: err=%v writes=%v", err, client.writes)
	}
}
