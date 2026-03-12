package controller

import (
	"awesomeProject/internal/service"
	"github.com/gin-gonic/gin"
	"net/http"
)

type ProcessController struct {
	svc service.ProcessService
}

func NewProcessController(s service.ProcessService) *ProcessController {
	return &ProcessController{svc: s}
}

func (c *ProcessController) GetProcessByKQL(ctx *gin.Context) {
	id := ctx.Param("q")
	user, err := c.svc.GetProcessByKQL(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, user)
}
