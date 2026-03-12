package routes

import (
	"awesomeProject/internal/controller"
	"awesomeProject/internal/repository"
	"awesomeProject/internal/service"
	"database/sql"

	"github.com/gin-gonic/gin"
)

func RegisterProcessRoutes(rg *gin.RouterGroup, db *sql.DB) {
	repo := repository.NewProcessRepository(db)
	svc := service.NewProcessService(repo)
	ctrl := controller.NewProcessController(svc)
	processRoutes := rg.Group("/processes")
	{
		processRoutes.GET("", ctrl.GetProcessByKQL) //TODO: .Search düşün bunu iyice
	}
}
