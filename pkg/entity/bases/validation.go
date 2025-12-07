package bases

import (
	"fmt"
	"strings"
)

type Specification[T any] interface {
	IsSatisfiedBy(entity T) bool
	ErrorMessage() string
}

type NotificationError struct {
	Errors []string
}

func (n *NotificationError) Error() string {
	return fmt.Sprintf("validation failed: %s", strings.Join(n.Errors, ", "))
}

func (n *NotificationError) Add(msg string) {
	n.Errors = append(n.Errors, msg)
}

func (n *NotificationError) HasErrors() bool {
	return len(n.Errors) > 0
}

type Validator[T any] struct {
	specs []Specification[T]
}

func NewValidator[T any](specs ...Specification[T]) *Validator[T] {
	return &Validator[T]{specs: specs}
}

func (v *Validator[T]) Validate(entity T) error {
	notification := &NotificationError{}

	for _, spec := range v.specs {
		if !spec.IsSatisfiedBy(entity) {
			notification.Add(spec.ErrorMessage())
		}
	}

	if notification.HasErrors() {
		return notification
	}
	return nil
}
