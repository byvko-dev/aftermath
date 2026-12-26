package handler

import "github.com/pkg/errors"

var (
	ErrSessionNotFound = errors.New("session not found")
	ErrFileTooLarge    = errors.New("file too large")
)
