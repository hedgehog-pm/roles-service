package spicedb

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"

	"github.com/hedgehog-pm/roles-service/internal/outbox"
)

type Writer struct {
	client client
}

func NewWriter(client client) *Writer {
	return &Writer{client: client}
}

func (writer *Writer) Write(ctx context.Context, messages []outbox.Message) error {
	batch := updates{index: make(map[relationship]int)}

	for _, message := range messages {
		if err := batch.apply(message); err != nil {
			return fmt.Errorf("outbox message %d: %w", message.ID, err)
		}
	}

	if len(batch.items) == 0 {
		return nil
	}

	_, err := writer.client.WriteRelationships(ctx, &v1.WriteRelationshipsRequest{Updates: batch.items})
	if err != nil {
		return fmt.Errorf("write SpiceDB relationships: %w", err)
	}

	return nil
}

func (batch *updates) apply(message outbox.Message) error {
	switch message.Type {
	case outbox.RoleCreated, outbox.RoleUpdated, outbox.RoleDeleted:
		var role outbox.Role
		if err := json.Unmarshal(message.Payload, &role); err != nil {
			return err
		}

		return batch.role(message.Type, role)
	case outbox.RoleAssigned, outbox.RoleRevoked:
		var assignment outbox.Assignment
		if err := json.Unmarshal(message.Payload, &assignment); err != nil {
			return err
		}

		return batch.assign(message.Type, assignment)
	case outbox.ProjectRoleAssignmentDeleted:
		var assignment outbox.ProjectRoleAssignment
		if err := json.Unmarshal(message.Payload, &assignment); err != nil {
			return err
		}

		return batch.deleteProjectAssignment(assignment)
	default:
		return fmt.Errorf("unknown event %q", message.Type)
	}
}

const (
	touch  = v1.RelationshipUpdate_OPERATION_TOUCH
	remove = v1.RelationshipUpdate_OPERATION_DELETE
)

type object struct {
	kind string
	id   string
}

func ref(kind string, id int) object {
	return object{kind: kind, id: strconv.Itoa(id)}
}

func (value object) reference() *v1.ObjectReference {
	return &v1.ObjectReference{ObjectType: value.kind, ObjectId: value.id}
}

type relationship struct {
	resource object
	relation string
	subject  object
}

type updates struct {
	index map[relationship]int
	items []*v1.RelationshipUpdate
}

func (batch *updates) add(op v1.RelationshipUpdate_Operation, resource object, relation string, subject object) {
	key := relationship{resource, relation, subject}
	if i, ok := batch.index[key]; ok {
		batch.items[i].Operation = op
		return
	}

	batch.index[key] = len(batch.items)
	batch.items = append(batch.items, &v1.RelationshipUpdate{
		Operation: op,
		Relationship: &v1.Relationship{
			Resource: resource.reference(), Relation: relation,
			Subject: &v1.SubjectReference{Object: subject.reference()},
		},
	})
}
