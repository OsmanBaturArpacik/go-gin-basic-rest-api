package main

import (
	"awesomeProject/internal/process"
	validator2 "awesomeProject/internal/validator"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func main() {
	r := gin.Default()

	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterValidation("kql", validator2.GetProcessByKQLValidator)
	}

	processHandler := process.NewProcessHandler()

	r.GET("/processes", processHandler.GetProcesses)

	r.Run(":8080")
}
