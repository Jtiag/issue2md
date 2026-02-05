package utils

import (
	"github.com/google/uuid"
)

// NewUUID generates and returns a new UUID string (version 4).
func NewUUID() string {
	return uuid.New().String()
}
