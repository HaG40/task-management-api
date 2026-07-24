package handler

import (
	"net/http"

	"task-manager-api/internal/model"
	"task-manager-api/internal/service"

	"github.com/gin-gonic/gin"
)

func CreateUser(c *gin.Context) {
	var newUser model.User

	if err := c.BindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid JSON",
			"details": err.Error()})
		return
	}

	user, err := service.CreateUser(newUser)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid Input",
			"details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, user)
}

func GetUsers(c *gin.Context) {
	users := []string{}
	c.JSON(http.StatusOK, gin.H{
		"message": users,
	})
}

func GetUser(c *gin.Context) {

}

func UpdateUser(c *gin.Context) {

}

func DeleteUser(c *gin.Context) {

}

func Register(c *gin.Context) {

}

func Login(c *gin.Context) {

}

func JWT(c *gin.Context) {

}
