package domain

type PermissionCode string

func PermissionCodes(values []string) []PermissionCode {
	codes := make([]PermissionCode, len(values))
	for i, value := range values {
		codes[i] = PermissionCode(value)
	}

	return codes
}
