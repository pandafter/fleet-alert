package validation

import "github.com/go-playground/validator/v10"

type Validator struct {
	v *validator.Validate
}

func New() *Validator { return &Validator{v: validator.New()} }

func (v *Validator) Validate(a any) error { return v.v.Struct(a) }
