package validator

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

type ValidationErrorItem struct {
	Field   string `json:"field"`
	Tag     string `json:"tag"`
	Message string `json:"message"`
}

func Validate(payload interface{}) []ValidationErrorItem {
	err := validate.Struct(payload)
	if err == nil {
		return nil
	}

	var errors []ValidationErrorItem
	if valErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range valErrors {
			field := strings.ToLower(e.Field())
			tag := e.Tag()
			msg := fmt.Sprintf("Field validation for '%s' failed on the '%s' tag", field, tag)
			errors = append(errors, ValidationErrorItem{
				Field:   field,
				Tag:     tag,
				Message: msg,
			})
		}
	} else {
		errors = append(errors, ValidationErrorItem{
			Field:   "general",
			Tag:     "error",
			Message: err.Error(),
		})
	}

	return errors
}
