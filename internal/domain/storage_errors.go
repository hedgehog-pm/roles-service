package domain

import "errors"

var (
	ErrProtected = errors.New("protected role or template")
	ErrNotFound  = errors.New("not found")
	ErrConflict  = errors.New("concurrent modification or duplicate")
)
