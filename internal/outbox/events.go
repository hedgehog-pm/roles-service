package outbox

import (
	"encoding/json"

	"github.com/hedgehog-pm/roles-service/internal/domain"
)

const (
	RoleCreated                  = "RoleCreated"
	RoleUpdated                  = "RoleUpdated"
	RoleDeleted                  = "RoleDeleted"
	RoleAssigned                 = "RoleAssigned"
	RoleRevoked                  = "RoleRevoked"
	ProjectRoleAssignmentDeleted = "ProjectRoleAssignmentDeleted"
)

type Message struct {
	ID      int64
	Type    string
	Payload json.RawMessage
}

type Role struct {
	RoleID        int                     `json:"role_id"`
	Kind          domain.RoleKind         `json:"kind"`
	ScopeType     domain.ScopeType        `json:"scope_type"`
	WorkspaceID   int                     `json:"workspace_id,omitempty"`
	Version       int64                   `json:"version"`
	Codes         []domain.PermissionCode `json:"codes"`
	PreviousCodes []domain.PermissionCode `json:"previous_codes,omitempty"`
	Assignments   []Recipient             `json:"assignments,omitempty"`
	ProjectIDs    []int                   `json:"project_ids,omitempty"`
}

type Recipient struct {
	TargetID int `json:"target_id"`
	UserID   int `json:"user_id"`
}

type Assignment struct {
	RoleID      int              `json:"role_id"`
	UserID      int              `json:"user_id"`
	TargetType  domain.ScopeType `json:"target_type"`
	TargetID    int              `json:"target_id"`
	ProjectID   int              `json:"project_id,omitempty"`
	Kind        domain.RoleKind  `json:"kind,omitempty"`
	WorkspaceID int              `json:"workspace_id,omitempty"`
}

type ProjectRoleAssignment struct {
	RoleID    int             `json:"role_id"`
	ProjectID int             `json:"project_id"`
	Kind      domain.RoleKind `json:"kind"`
}
