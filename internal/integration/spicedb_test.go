package integration_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"testing"
	"time"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/projectroles"
	"github.com/hedgehog-pm/roles-service/internal/generated/api/systemroles"
	outboxrepo "github.com/hedgehog-pm/roles-service/internal/repository/outbox"
	"github.com/hedgehog-pm/roles-service/internal/spicedb"
	"github.com/hedgehog-pm/roles-service/internal/storage/postgres"
	"github.com/hedgehog-pm/roles-service/internal/usecase/syncrelations"
)

type spiceClient struct {
	requests []*v1.WriteRelationshipsRequest
	err      error
}

func (client *spiceClient) WriteRelationships(_ context.Context, request *v1.WriteRelationshipsRequest, _ ...grpc.CallOption) (*v1.WriteRelationshipsResponse, error) {
	client.requests = append(client.requests, request)
	if client.err != nil {
		return nil, client.err
	}

	return &v1.WriteRelationshipsResponse{}, nil
}

func (f *fixture) syncWorker(client *spiceClient) *syncrelations.Usecase {
	return syncrelations.New(outboxrepo.NewPostgres(f.db), postgres.NewTransactor(f.db), spicedb.NewWriter(client))
}

func (client *spiceClient) next(t *testing.T, worker *syncrelations.Usecase) []string {
	t.Helper()

	count := len(client.requests)

	ok, err := worker.Do(t.Context())
	if err != nil || !ok || len(client.requests) != count+1 {
		t.Fatalf("expected a single write, processed=%v err=%v calls=%d", ok, err, len(client.requests)-count)
	}

	request := client.requests[count]
	if len(request.OptionalPreconditions) != 0 {
		t.Fatal("unexpected preconditions")
	}

	var updates []string

	for _, update := range request.Updates {
		rel := update.Relationship
		updates = append(updates, fmt.Sprintf("%s %s:%s#%s@%s:%s", update.Operation, rel.Resource.ObjectType,
			rel.Resource.ObjectId, rel.Relation, rel.Subject.Object.ObjectType, rel.Subject.Object.ObjectId))
	}

	return updates
}

func TestOutboxRetryBeforeRevocation(t *testing.T) {
	f := setup(t)
	f.initialize(t)
	f.apply(t, create(workspace(7), 0, 1), create(project(42), 7, 1))

	client := &spiceClient{}
	worker := f.syncWorker(client)

	ws := client.next(t, worker)
	if !slices.Contains(ws, "OPERATION_TOUCH workspace/workspace:7#system@system/system:1") ||
		!slices.Contains(ws, fmt.Sprintf("OPERATION_TOUCH role/role:%d#assigned_user@user/user:1", f.builtin(t, 7, domain.WorkspaceOwner).ID)) {
		t.Fatal(ws)
	}

	projectInit := client.next(t, worker)
	if !slices.Contains(projectInit, "OPERATION_TOUCH project/project:42#workspace@workspace/workspace:7") ||
		!slices.Contains(projectInit, fmt.Sprintf("OPERATION_TOUCH project/project:42#participant_role@role/projectassignment:42_%d", f.builtin(t, 7, domain.ProjectParticipant).ID)) ||
		!slices.Contains(projectInit, fmt.Sprintf("OPERATION_TOUCH role/projectassignment:42_%d#assigned_user@user/user:1", f.builtin(t, 7, domain.ProjectOwner).ID)) {
		t.Fatal(projectInit)
	}

	role := decode[projectroles.ProjectRole](t, f.request(t, "POST", projectRoles, `{"name":"QA","permission_codes":["project.issue.view"]}`, 201))
	path := fmt.Sprintf("/projects/42/roles/%d/assignments/1", role.ID)
	f.request(t, "PUT", path, "", 201)
	f.request(t, "PUT", path, "", 200)
	f.request(t, "DELETE", path, "", 204)

	id := strconv.Itoa(role.ID)

	created := client.next(t, worker)
	if !slices.Equal(created, []string{
		"OPERATION_TOUCH role/projectrole:" + id + "#workspace@workspace/workspace:7",
		"OPERATION_TOUCH role/projectrole:" + id + "#enabled_issue_view@user/user:*",
	}) {
		t.Fatal(created)
	}

	client.err = errors.New("SpiceDB unavailable")

	ok, err := worker.Do(t.Context())
	if ok || !errors.Is(err, client.err) {
		t.Fatalf("failed delivery: processed=%v err=%v", ok, err)
	}

	const pending = "SELECT count(*) FROM outbox_messages WHERE spicedb_batch IS NOT NULL AND spicedb_delivered_at IS NULL"
	checkCount(t, f.db, 3, pending)

	failed := client.requests[len(client.requests)-1]
	client.err = nil

	grant := client.next(t, f.syncWorker(client))
	if !proto.Equal(failed, client.requests[len(client.requests)-1]) || !slices.Equal(grant, []string{
		"OPERATION_TOUCH project/project:42#role_assignment@role/projectassignment:42_" + id,
		"OPERATION_TOUCH role/projectassignment:42_" + id + "#role@role/projectrole:" + id,
		"OPERATION_TOUCH role/projectassignment:42_" + id + "#assigned_user@user/user:1",
	}) {
		t.Fatal(grant)
	}

	checkCount(t, f.db, 1, pending+" AND event_type='RoleRevoked'")

	revoke := client.next(t, worker)
	if !slices.Equal(revoke, []string{
		"OPERATION_DELETE role/projectassignment:42_" + id + "#assigned_user@user/user:1",
		"OPERATION_DELETE project/project:42#role_assignment@role/projectassignment:42_" + id,
		"OPERATION_DELETE role/projectassignment:42_" + id + "#role@role/projectrole:" + id,
	}) {
		t.Fatal(revoke)
	}

	checkCount(t, f.db, 0, pending)

	if ok, err := worker.Do(t.Context()); ok || err != nil {
		t.Fatalf("idle worker: processed=%v err=%v", ok, err)
	}
}

func TestOutboxPermissionDiffAndCleanup(t *testing.T) {
	f := setup(t)
	f.initialize(t)
	f.apply(t, create(workspace(7), 0, 1), create(project(42), 7, 1))

	role := decode[projectroles.ProjectRole](t, f.request(t, "POST", projectRoles, `{"name":"QA","permission_codes":["project.issue.view","project.view"]}`, 201))
	id := strconv.Itoa(role.ID)
	path := projectRoles + "/" + id
	f.request(t, "PUT", path, `{"name":"QA","permission_codes":["project.issue.edit","project.view"],"expected_version":1}`, 200)
	f.apply(t, join("qa", project(42), 8, role.ID), leave("exit", workspace(7), 8))
	f.request(t, "DELETE", path+"?expected_version=2", "", 204)

	client := &spiceClient{}
	worker := f.syncWorker(client)

	for range 3 {
		client.next(t, worker)
	}

	updated := client.next(t, worker)
	if !slices.Equal(updated, []string{
		"OPERATION_TOUCH role/projectrole:" + id + "#enabled_issue_edit@user/user:*",
		"OPERATION_DELETE role/projectrole:" + id + "#enabled_issue_view@user/user:*",
	}) {
		t.Fatal(updated)
	}

	client.next(t, worker)

	left := client.next(t, worker)
	if len(left) != 5 || !slices.Contains(left, "OPERATION_DELETE role/projectassignment:42_"+id+"#assigned_user@user/user:8") ||
		!slices.Contains(left, "OPERATION_DELETE project/project:42#role_assignment@role/projectassignment:42_"+id) ||
		!slices.Contains(left, "OPERATION_DELETE role/projectassignment:42_"+id+"#role@role/projectrole:"+id) {
		t.Fatal(left)
	}

	deleted := client.next(t, worker)
	if !slices.Equal(deleted, []string{
		"OPERATION_DELETE role/projectrole:" + id + "#workspace@workspace/workspace:7",
		"OPERATION_DELETE role/projectrole:" + id + "#enabled_issue_edit@user/user:*",
		"OPERATION_DELETE role/projectrole:" + id + "#enabled_view@user/user:*",
	}) {
		t.Fatal(deleted)
	}
}

func TestOutboxSkipsHistory(t *testing.T) {
	db, migrations := database(t, "")
	if _, err := migrations.UpTo(t.Context(), 7); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(t.Context(), `INSERT INTO outbox_messages(event_type,aggregate_id,payload) VALUES ('RoleAssigned',17,'{}')`); err != nil {
		t.Fatal(err)
	}

	if _, err := migrations.Up(t.Context()); err != nil {
		t.Fatal(err)
	}

	f := newFixture(t, db)
	role := decode[systemroles.SystemRole](t, f.request(t, "POST", "/system/roles", `{"name":"QA","permission_codes":["system.workspace.create"]}`, 201))
	id := strconv.Itoa(role.ID)
	f.request(t, "PUT", "/system/roles/"+id+"/assignments/8", "", 201)
	f.request(t, "DELETE", "/system/roles/"+id+"?expected_version=1", "", 204)

	client := &spiceClient{}
	worker := f.syncWorker(client)
	grant := "system/system:1#grant_workspace_create@role/role:" + id
	user := "role/role:" + id + "#assigned_user@user/user:8"

	if !slices.Equal(client.next(t, worker), []string{"OPERATION_TOUCH " + grant}) ||
		!slices.Equal(client.next(t, worker), []string{"OPERATION_TOUCH " + user}) ||
		!slices.Equal(client.next(t, worker), []string{"OPERATION_DELETE " + user, "OPERATION_DELETE " + grant}) {
		t.Fatal(client.requests)
	}

	checkCount(t, db, 1, "SELECT count(*) FROM outbox_messages WHERE spicedb_batch IS NULL AND spicedb_delivered_at IS NULL")
}

func TestOutboxWaitsForUncommittedGrant(t *testing.T) {
	f := setup(t)
	role := decode[systemroles.SystemRole](t, f.request(t, "POST", "/system/roles", `{"name":"QA","permission_codes":["system.workspace.create"]}`, 201))
	path := "/system/roles/" + strconv.Itoa(role.ID) + "/assignments/8"
	f.request(t, "PUT", path, "", 201)
	f.request(t, "DELETE", path, "", 204)

	client := &spiceClient{}
	worker := f.syncWorker(client)
	client.next(t, worker)

	second := &spiceClient{}
	other := f.syncWorker(second)
	rollback := errors.New("rollback after write")
	tx := postgres.NewTransactor(f.db)

	locked := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)

	go func(ctx context.Context) {
		done <- tx.InTx(ctx, func(ctx context.Context) error {
			ok, err := worker.Do(ctx)
			if err != nil {
				return err
			}

			if !ok {
				return errors.New("first worker skipped the grant")
			}

			close(locked)

			select {
			case <-release:
				return rollback
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}(t.Context())

	select {
	case err := <-done:
		t.Fatalf("first worker failed: %v", err)
	case <-locked:
	}

	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()

	processed, err := other.Do(ctx)

	close(release)

	if firstErr := <-done; !errors.Is(firstErr, rollback) {
		t.Fatal(firstErr)
	}

	if processed || err == nil || !errors.Is(ctx.Err(), context.DeadlineExceeded) || len(second.requests) != 0 {
		t.Fatalf("expected blocked worker: processed=%v calls=%d err=%v", processed, len(second.requests), err)
	}

	second.next(t, other)

	if !proto.Equal(client.requests[1], second.requests[0]) {
		t.Fatal("grant changed after transaction rollback")
	}

	revoke := second.next(t, other)
	if !slices.Equal(revoke, []string{"OPERATION_DELETE role/role:" + strconv.Itoa(role.ID) + "#assigned_user@user/user:8"}) {
		t.Fatal(revoke)
	}
}

func TestProjectAssignmentLifetime(t *testing.T) {
	f := setup(t)
	f.initialize(t)
	f.apply(t, create(workspace(7), 0, 1), create(project(42), 7, 1), create(project(43), 7, 1), join("second", project(42), 8, 0))

	role := decode[projectroles.ProjectRole](t, f.request(t, "POST", projectRoles, `{"name":"QA","permission_codes":["project.view"]}`, 201))
	id := strconv.Itoa(role.ID)
	path := "/projects/42/roles/" + id + "/assignments/"
	f.request(t, "PUT", path+"1", "", 201)
	f.request(t, "PUT", path+"8", "", 201)
	f.request(t, "PUT", "/projects/43/roles/"+id+"/assignments/1", "", 201)

	client := &spiceClient{}
	worker := f.syncWorker(client)

	for {
		ok, err := worker.Do(t.Context())
		if err != nil {
			t.Fatal(err)
		}

		if !ok {
			break
		}
	}

	const deleted = `SELECT count(*) FROM outbox_messages WHERE event_type='ProjectRoleAssignmentDeleted' AND aggregate_id=$1`

	f.request(t, "DELETE", path+"1", "", 204)
	checkCount(t, f.db, 0, deleted, role.ID)
	f.request(t, "DELETE", path+"8", "", 204)
	f.request(t, "DELETE", path+"8", "", 204)
	checkCount(t, f.db, 1, deleted, role.ID)
	checkCount(t, f.db, 1, deleted+" AND payload->>'project_id'='42'", role.ID)
	f.request(t, "PUT", path+"8", "", 201)

	first := client.next(t, worker)
	if !slices.Equal(first, []string{"OPERATION_DELETE role/projectassignment:42_" + id + "#assigned_user@user/user:1"}) {
		t.Fatal(first)
	}

	last := client.next(t, worker)
	if len(last) != 3 || !slices.Contains(last, "OPERATION_DELETE project/project:42#role_assignment@role/projectassignment:42_"+id) {
		t.Fatal(last)
	}

	again := client.next(t, worker)
	if len(again) != 3 || !slices.Contains(again, "OPERATION_TOUCH project/project:42#role_assignment@role/projectassignment:42_"+id) {
		t.Fatal(again)
	}
}

func TestLastProjectParticipantLeaves(t *testing.T) {
	f := setup(t)
	f.initialize(t)
	f.apply(t, create(workspace(7), 0, 1), create(project(42), 7, 1), leave("last", project(42), 1))

	client := &spiceClient{}
	worker := f.syncWorker(client)
	client.next(t, worker)
	client.next(t, worker)

	id := strconv.Itoa(f.builtin(t, 7, domain.ProjectParticipant).ID)

	left := client.next(t, worker)
	if len(left) != 7 || !slices.Contains(left, "OPERATION_DELETE project/project:42#participant_role@role/projectassignment:42_"+id) {
		t.Fatal(left)
	}

	f.apply(t, join("back", project(42), 1, 0))

	back := client.next(t, worker)
	if !slices.Contains(back, "OPERATION_TOUCH project/project:42#participant_role@role/projectassignment:42_"+id) {
		t.Fatal(back)
	}
}
