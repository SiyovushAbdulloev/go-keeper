package error

import (
	"errors"
)

var (
	ErrSomethingWentWrong     = errors.New("something went wrong")
	ErrInvalidValue           = errors.New("invalid value")
	ErrNotFoundEntity         = errors.New("not found")
	ErrPasswordNotMatchEntity = errors.New("password not match")
)
