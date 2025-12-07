package vo

import (
	"errors"
	"regexp"
	"strings"
)

var emailRegex = regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,4}$`)

type Email struct {
	value string
}

func NewEmail(address string) (Email, error) {
	address = strings.TrimSpace(strings.ToLower(address))
	if address == "" {
		return Email{}, errors.New("email não pode ser vazio")
	}
	if !emailRegex.MatchString(address) {
		return Email{}, errors.New("email inválido")
	}
	return Email{value: address}, nil
}

func (e Email) Value() string {
	return e.value
}

func (e Email) Equals(other Email) bool {
	return e.value == other.value
}
