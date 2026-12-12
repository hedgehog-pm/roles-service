package spicedb

import (
	"fmt"
	"slices"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	contracts "github.com/hedgehog-pm/authz-contracts"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	"github.com/hedgehog-pm/roles-service/internal/outbox"
)

func (batch *updates) role(event string, role outbox.Role) error {
	if role.RoleID <= 0 {
		return fmt.Errorf("invalid role ID %d", role.RoleID)
	}

	if _, err := domain.DefinitionScope(role.ScopeType, role.WorkspaceID); err != nil {
		return err
	}

	before, after := role.PreviousCodes, role.Codes

	switch event {
	case outbox.RoleCreated:
		batch.parents(touch, role)
	case outbox.RoleDeleted:
		batch.parents(remove, role)

		if err := batch.clearAssignments(role); err != nil {
			return err
		}

		before, after = role.Codes, nil
	}

	if err := batch.permissions(touch, role, after, before); err != nil {
		return err
	}

	return batch.permissions(remove, role, before, after)
}

func (batch *updates) parents(op v1.RelationshipUpdate_Operation, role outbox.Role) {
	workspace := ref(string(contracts.TypeWorkspace), role.WorkspaceID)
	if role.ScopeType == domain.ScopeProject {
		batch.add(op, ref(string(contracts.TypeProjectrole), role.RoleID), string(contracts.ProjectroleWorkspace), workspace)
	}

	if role.Kind == domain.WorkspaceParticipant {
		batch.add(op, workspace, string(contracts.WorkspaceSystem), ref(string(contracts.TypeSystem), domain.System().ID))
		batch.add(op, workspace, string(contracts.WorkspaceParticipantRole), ref(string(contracts.TypeRole), role.RoleID))
	}
}

func (batch *updates) permissions(op v1.RelationshipUpdate_Operation, role outbox.Role, codes, exclude []domain.PermissionCode) error {
	resource := ref(string(contracts.TypeSystem), domain.System().ID)
	subject := ref(string(contracts.TypeRole), role.RoleID)

	switch role.ScopeType {
	case domain.ScopeSystem:
	case domain.ScopeWorkspace:
		resource = ref(string(contracts.TypeWorkspace), role.WorkspaceID)
	case domain.ScopeProject:
		resource = ref(string(contracts.TypeProjectrole), role.RoleID)
		subject = object{kind: string(contracts.TypeUser), id: "*"}
	}

	for _, code := range codes {
		relation, ok := permissionRelations[role.ScopeType][code]
		if !ok {
			return fmt.Errorf("unknown %s role permission %q", role.ScopeType, code)
		}

		if !slices.Contains(exclude, code) {
			batch.add(op, resource, relation, subject)
		}
	}

	return nil
}

func (batch *updates) clearAssignments(role outbox.Role) error {
	for _, recipient := range role.Assignments {
		if role.ScopeType == domain.ScopeProject {
			batch.projectRole(remove, recipient.TargetID, role.RoleID)
		}

		err := batch.assign(outbox.RoleRevoked, outbox.Assignment{
			TargetType: role.ScopeType, TargetID: recipient.TargetID, RoleID: role.RoleID, UserID: recipient.UserID,
		})
		if err != nil {
			return err
		}
	}

	for _, projectID := range role.ProjectIDs {
		batch.projectRole(remove, projectID, role.RoleID)
	}

	return nil
}
