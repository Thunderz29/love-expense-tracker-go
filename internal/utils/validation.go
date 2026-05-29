package utils

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

func FormatValidationError(err error) string {

	var errors []string

	for _, err := range err.(validator.ValidationErrors) {

		switch err.Tag() {

		case "required":
			errors = append(errors, err.Field()+" is required")

		case "email":
			errors = append(errors, err.Field()+" must be valid email")

		case "min":
			errors = append(
				errors,
				err.Field()+" minimum length is "+err.Param(),
			)
		}
	}

	return strings.Join(errors, ", ")
}
