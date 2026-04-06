package domain

import "errors"

var (
	ErrDuplicate    = errors.New("duplicate event")
	ErrNotFound     = errors.New("not found")
	ErrInvalidInput = errors.New("invalid input")
)
