package service

import "errors"

var (
	ErrEmptyEventName    = errors.New("event name is required")
	ErrInvalidProperties = errors.New("properties must be a valid HSON object")
	ErrInvalidMinutes    = errors.New("minutes must be between 1 and 1440")
)
