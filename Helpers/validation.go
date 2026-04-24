package helpers

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

func FormatValidationError(err error) map[string]string {
	errors := make(map[string]string)

	for _, e := range err.(validator.ValidationErrors) {
		field := strings.ToLower(e.Field())
		tag := e.Tag()

		switch tag {
		case "required":
			errors[field] = field + " wajib diisi"
		case "max":
			errors[field] = field + " maksimal " + e.Param() + " karakter"
		case "email":
			errors[field] = field + " harus berupa email valid"
		default:
			errors[field] = field + " tidak valid"
		}
	}

	return errors
}
