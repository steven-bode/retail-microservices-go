package security

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

// GoPlaygroundValidator ist die go-playground/validator Implementierung
type GoPlaygroundValidator struct {
	validate *validator.Validate
}

func NewGoPlaygroundValidator() Validator {
	return &GoPlaygroundValidator{
		validate: validator.New(),
	}
}

// Validate validiert ein Struct
func (v *GoPlaygroundValidator) Validate(value interface{}) error {
	if err := v.validate.Struct(value); err != nil {
		// Parse validation errors
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			return fmt.Errorf("validation failed: %s", formatValidationErrors(validationErrors))
		}
		return err
	}
	return nil
}

// ValidateVar validiert einen einzelnen Wert
func (v *GoPlaygroundValidator) ValidateVar(value interface{}, tag string) error {
	return v.validate.Var(value, tag)
}

// formatValidationErrors formatiert Validation Errors
func formatValidationErrors(errs validator.ValidationErrors) string {
	result := ""
	for i, err := range errs {
		if i > 0 {
			result += "; "
		}
		result += fmt.Sprintf("%s: %s", err.Field(), err.Tag())
	}
	return result
}
