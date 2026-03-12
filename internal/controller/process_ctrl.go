package controller

import (
	"awesomeProject/internal/query"
	"awesomeProject/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ProcessController struct {
	svc service.ProcessService
}

func NewProcessController(s service.ProcessService) *ProcessController {
	return &ProcessController{svc: s}
}

func (pc *ProcessController) GetProcessByKQL(ctx *gin.Context) {
	var query query.SearchProcessQuery

	// 1. ADIM: Burada "kql" kuralı otomatik çalışır.
	// Eğer format hatalıysa (mesela içinde ":" yoksa) direkt buraya düşer.
	if err := ctx.ShouldBindQuery(&query); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Sorgu formatı hatalı! Örn: field:value AND field2:value2",
			"details": err.Error(),
		})
		return
	}

	// 2. ADIM: SERVICE CALL
	result, err := pc.svc.GetProcessesByKQL(query.KQL)

	// 3. ADIM: ERROR HANDLING
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Servis hatası: " + err.Error()})
		return
	}

	// 4. ADIM: RESPONSE MAPPING
	message := "Arama başarılı"
	if len(result) == 0 {
		message = "Kriterlere uygun sonuç bulunamadı"
	}

	ctx.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": message,
		"data":    result,
	})
}
