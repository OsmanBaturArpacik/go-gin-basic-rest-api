package routes

import (
	"github.com/gin-gonic/gin/binding"
	vld "github.com/go-playground/validator/v10"

	"awesomeProject/internal/validator"
)

func RegisterCustomValidators() {
	if v, ok := binding.Validator.Engine().(*vld.Validate); ok {
		v.RegisterValidation("kql", validator.GetProcessByKQLValidator)
	}
}
