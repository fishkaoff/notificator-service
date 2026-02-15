package errs

import "errors"

var (
	ErrInternalError = errors.New("internal error")

	ErrEmptyName    = errors.New("name cannot be empty")
	ErrEmptyPhone   = errors.New("phone cannot be empty")
	ErrEmptyProduct = errors.New("product cannot be empty")
)
