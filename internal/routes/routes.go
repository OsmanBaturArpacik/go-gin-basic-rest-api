package routes

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	_ "github.com/glebarez/go-sqlite"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	db, err := sql.Open("sqlite", "./database/processes.db")
	if err != nil {
		panic(err)
	}
	err = db.Ping()
	if err != nil {
		panic("DB Bağlantı Hatası: " + err.Error())
	}

	v1 := r.Group("/api/v1")
	RegisterProcessRoutes(v1, db)
	RegisterCustomValidators()

	return r
}
