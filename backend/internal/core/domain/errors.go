package domain

import (
	"errors"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrDuplicate = errors.New("already exists")
)

// ErrInUse: the row is still referenced (e.g. a category that tasks belong to).
var ErrInUse = errors.New("still in use")

// ErrBadReference: a link points at something that does not exist; Detail names the missing kind.
type ErrBadReference struct{ Detail string }

func (e ErrBadReference) Error() string { return "unknown " + e.Detail }

type ValidationError string

func (e ValidationError) Error() string { return string(e) }
