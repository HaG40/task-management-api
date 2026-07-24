package repository

import (
	"fmt"
	"task-manager-api/internal/database"
	"task-manager-api/internal/model"

	"github.com/gin-gonic/gin"
)

func CreateUser(newUser model.User) (model.User, error) {
	fmt.Println("Text From Repo")

	if err := database.DB.Create(&newUser).Error; err != nil {
		return model.User{}, err
	}

	return newUser, nil
}

func GetUsers(c *gin.Context) {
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
