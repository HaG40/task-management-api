package main

import (
	"log"
	"net/http"
	"task-manager-api/internal/database"

	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	r := gin.Default()
	envpath := "../../.env"
	err := godotenv.Load(envpath)
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	if database.DB == nil {
		database.ConnectDatabase()
	}

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "API is running",
		})
	})

	port := os.Getenv("PORT")
	r.Run(":" + port)
}
