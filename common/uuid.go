package common

import (
	"github.com/gofrs/uuid"
	"strings"
)

func NewUUID() string {
	id := uuid.Must(uuid.NewV4()).String()
	id = strings.ReplaceAll(id, "-", "")
	return id
}
