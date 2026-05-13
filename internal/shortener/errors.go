package shortener

import "errors"

var (
	ErrInvalidLength = errors.New("shortener: length must be > 0")
	ErrNotFound      = errors.New("shortener: code not found")
)
