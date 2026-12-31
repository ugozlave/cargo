package cargo

import "errors"

var (
	ErrNilBuilder = errors.New("builder function cannot be nil")
	ErrEmptyKey   = errors.New("key cannot be empty")
	ErrEmptyValue = errors.New("value cannot be empty")
)
