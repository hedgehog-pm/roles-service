package domain

type PermissionDescriptor struct {
	Code        PermissionCode
	ScopeType   ScopeType
	Group       string
	Title       string
	Description string
}
