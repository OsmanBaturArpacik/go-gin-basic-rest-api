package main

import (
	"awesomeProject/internal/routes"
)

func main() {
	r := routes.SetupRouter()
	r.Run(":8080")
}
