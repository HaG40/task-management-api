package main

import (
	"task-manager-api/internal/database"
	"task-manager-api/internal/routes"
)

func main() {
	routes.SetupRoutes()

	if database.DB == nil {
		database.ConnectDatabase()
	}

}
