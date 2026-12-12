package spicedb

import (
	"fmt"
	"strconv"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	contracts "github.com/hedgehog-pm/authz-contracts"

	"github.com/hedgehog-pm/roles-service/internal/domain"
	"github.com/hedgehog-pm/roles-service/internal/outbox"
)

func assignmentRef(projectID, roleID int) object {
	return object{kind: string(contracts.TypeProjectassignment), id: strconv.Itoa(projectID) + "_" + strconv.Itoa(roleID)}
}

func (batch *updates) projectRole(op v1.RelationshipUpdate_Operation, projectID, roleID int) {
	assignment := assignmentRef(projectID, roleID)
	batch.add(op, ref(string(contracts.TypeProject), projectID), string(contracts.ProjectRoleAssignment), assignment)
	batch.add(op, assignment, string(contracts.ProjectassignmentRole), ref(string(contracts.TypeProjectrole), roleID))
}

func (batch *updates) assign(event string, a outbox.Assignment) error {
	target := domain.Scope{Type: a.TargetType, ID: a.TargetID}
	if err := target.Validate(); err != nil {
		return err
	}

	if a.UserID <= 0 || a.RoleID <= 0 {
		return fmt.Errorf("invalid assignment for role %d and user %d", a.RoleID, a.UserID)
	}

	op := touch
	if event == outbox.RoleRevoked {
		op = remove
	}

	user := ref(string(contracts.TypeUser), a.UserID)
	if a.TargetType != domain.ScopeProject {
		batch.add(op, ref(string(contracts.TypeRole), a.RoleID), string(contracts.RoleAssignedUser), user)
		return nil
	}

	assignment := assignmentRef(a.TargetID, a.RoleID)

	if op == touch {
		batch.projectRole(touch, a.TargetID, a.RoleID)

		if a.Kind == domain.ProjectParticipant {
			if a.WorkspaceID <= 0 {
				return fmt.Errorf("missing workspace for project %d", a.TargetID)
			}

			project := ref(string(contracts.TypeProject), a.TargetID)
			batch.add(touch, project, string(contracts.ProjectWorkspace), ref(string(contracts.TypeWorkspace), a.WorkspaceID))
			batch.add(touch, project, string(contracts.ProjectParticipantRole), assignment)
		}
	}

	batch.add(op, assignment, string(contracts.ProjectassignmentAssignedUser), user)

	return nil
}

func (batch *updates) deleteProjectAssignment(a outbox.ProjectRoleAssignment) error {
	if a.ProjectID <= 0 || a.RoleID <= 0 {
		return fmt.Errorf("invalid project assignment for project %d and role %d", a.ProjectID, a.RoleID)
	}

	if err := a.Kind.Validate(domain.ScopeProject); err != nil {
		return err
	}

	batch.projectRole(remove, a.ProjectID, a.RoleID)

	if a.Kind == domain.ProjectParticipant {
		project := ref(string(contracts.TypeProject), a.ProjectID)
		batch.add(remove, project, string(contracts.ProjectParticipantRole), assignmentRef(a.ProjectID, a.RoleID))
	}

	return nil
}
