package domain

import "time"

type RoleAssignment struct {
	roleID     int
	target     Scope
	userID     int
	assignedBy int
	assignedAt time.Time
}

func NewRoleAssignment(
	roleID int,
	userID int,
	assignedBy int,
	target Scope,
) (RoleAssignment, error) {
	if roleID <= 0 {
		return RoleAssignment{}, NewError(CodeInvalidInput, "role ID must be positive")
	}

	if userID <= 0 {
		return RoleAssignment{}, NewError(CodeInvalidInput, "user ID must be positive")
	}

	if assignedBy <= 0 {
		return RoleAssignment{}, NewError(CodeInvalidInput, "assigned by ID must be positive")
	}

	if err := target.Validate(); err != nil {
		return RoleAssignment{}, err
	}

	return RoleAssignment{
		roleID:     roleID,
		target:     target,
		userID:     userID,
		assignedBy: assignedBy,
		assignedAt: time.Now().UTC(),
	}, nil
}

func (a RoleAssignment) RoleID() int {
	return a.roleID
}

func (a RoleAssignment) UserID() int {
	return a.userID
}

func (a RoleAssignment) AssignedBy() int {
	return a.assignedBy
}

func (a RoleAssignment) AssignedAt() time.Time {
	return a.assignedAt
}

func (a RoleAssignment) Target() Scope {
	return a.target
}

func RestoreRoleAssignment(roleID, userID, assignedBy int, target Scope, assignedAt time.Time) (RoleAssignment, error) {
	if roleID <= 0 || userID <= 0 || assignedBy <= 0 || target.Validate() != nil || assignedAt.IsZero() {
		return RoleAssignment{}, NewError(CodeInvalidInput, "invalid persisted assignment")
	}

	return RoleAssignment{roleID: roleID, target: target, userID: userID, assignedBy: assignedBy, assignedAt: assignedAt}, nil
}
