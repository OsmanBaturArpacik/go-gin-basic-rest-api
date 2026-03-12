package process

import (
	"awesomeProject/internal/model"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ProcessHandler struct {
	// İleride buraya service inject edebilirsin: svc ProcessService
}

func NewProcessHandler() *ProcessHandler {
	return &ProcessHandler{}
}

func (h *ProcessHandler) GetProcesses(c *gin.Context) {
	var input model.SearchProcessQuery

	// Spring'deki @Valid karşılığı:
	if err := c.ShouldBindQuery(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "KQL Validation Failed: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": input.Query, "status": "valid"})
}
