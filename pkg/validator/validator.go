package validator

import "strings"

type Validator struct{}

func New() *Validator {
	return &Validator{}
}

func (v *Validator) ValidateEmail(email string) bool {
	return strings.Contains(email, "@")
}

func (v *Validator) ValidateName(name string) bool {
	return len(name) > 0
}
