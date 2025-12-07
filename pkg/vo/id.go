package vo

import (
	"errors"
	"github.com/google/uuid"
)

type ID struct {
	value uuid.UUID
}

func NewID() ID {
	return ID{value: uuid.New()}
}

func ParseID(s string) (ID, error) {
	parsed, err := uuid.Parse(s)
	if err != nil {
		return ID{}, errors.New("formato de ID inválido")
	}
	return ID{value: parsed}, nil
}

func (id ID) String() string {
	return id.value.String()
}

func (id ID) Equals(other ID) bool {
	return id.value == other.value
}
