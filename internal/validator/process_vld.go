package validator

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

// GetProcessByKQLValidator: Sadece format kontrolü yapar
var GetProcessByKQLValidator validator.Func = func(fl validator.FieldLevel) bool {
	query, ok := fl.Field().Interface().(string)
	if !ok || query == "" {
		return false
	}

	parts := strings.Split(query, " AND ")
	for _, part := range parts {
		if !strings.Contains(part, ":") {
			return false
		}
	}
	return true
}
