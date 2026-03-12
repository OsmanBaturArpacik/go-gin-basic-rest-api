package validator

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

var GetProcessByKQLValidator validator.Func = func(fl validator.FieldLevel) bool {
	query, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}

	return len(query) > 0 && strings.Contains(strings.ToLower(query), "where")
}
