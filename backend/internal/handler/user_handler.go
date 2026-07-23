package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetUsers(c *gin.Context) {
	users := []string{}
	c.JSON(http.StatusOK, gin.H{
		"message": users,
	})
}
