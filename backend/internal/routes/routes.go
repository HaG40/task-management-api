package routes

import (
	"log"
	"net/http"
	"os"
	"task-manager-api/internal/handler"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func SetupRoutes() {
	r := gin.Default()
	envpath := "../../.env"
	err := godotenv.Load(envpath)
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "API is running",
		})
	})

	r.GET("/users", handler.GetUsers)
	r.GET("/user/:id", handler.GetUser)
	r.POST("/user", handler.CreateUser)
	r.PUT("/user/:id", handler.UpdateUser)
	r.DELETE("/user/:id", handler.DeleteUser)

	port := os.Getenv("PORT")
	r.Run(":" + port)
}
