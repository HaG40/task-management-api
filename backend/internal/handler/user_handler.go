package handler

import (
	"errors"
	"net/http"
	"strconv"

	"task-manager-api/internal/model"
	"task-manager-api/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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
			"error":   "Failed to create user",
			"details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, user)
}

func GetUsers(c *gin.Context) {
	var users []model.User
	users, err := service.GetUsers()
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":  "Failed to query all users",
			"detail": err,
		})
		return
	}

	c.JSON(http.StatusOK, users)
}

func GetUser(c *gin.Context) {
	var user model.User

	paramID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid user ID",
			"detail": err,
		})
		return
	}

	user, err = service.GetUser(paramID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":  "Failed to query specific user by ID",
			"detail": err,
		})
		return
	}
	c.JSON(http.StatusOK, user)
}

func UpdateUser(c *gin.Context) {
	var editUser model.User

	if err := c.BindJSON(&editUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid JSON Form",
			"detail": err,
		})
		return
	}

	paramID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid user ID",
			"detail": err,
		})
		return
	}

	user, err := service.UpdateUser(editUser, paramID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error":  "User not found",
				"detail": "No user found with the given ID",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to update user",
			"detail": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, user)
}

func DeleteUser(c *gin.Context) {
	paramID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid user ID",
			"detail": err,
		})
		return
	}

	deletedUser, err := service.DeleteUser(paramID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Failed to delete user",
			"detail": err,
		})
		return
	}

	c.JSON(http.StatusNoContent, deletedUser)

}

func Register(c *gin.Context) {

}

func Login(c *gin.Context) {

}

func JWT(c *gin.Context) {

}
