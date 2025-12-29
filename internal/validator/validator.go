package validator

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func Init() {
	if validate == nil {
		validate = validator.New()
	}
}

func Validate(i interface{}) error {
	if validate == nil {
		Init()
	}

	if err := validate.Struct(i); err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			for _, e := range validationErrors {
				return fmt.Errorf("field '%s' failed validation: %s", e.Field(), e.Tag())
			}
		}
		return err
	}
	return nil
}
