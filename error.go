package cargo

import "errors"

var (
	ErrNilBuilder      = errors.New("builder function cannot be nil")
	ErrServiceNotFound = errors.New("service not found")
	ErrScopeNotFound   = errors.New("scope not found")
)
