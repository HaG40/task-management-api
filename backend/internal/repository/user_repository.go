package repository

import (
	"task-manager-api/internal/database"
	"task-manager-api/internal/model"

	"github.com/gin-gonic/gin"
)

func CreateUser(newUser model.User) (model.User, error) {

	if err := database.DB.Create(&newUser).Error; err != nil {
		return model.User{}, err
	}

	return newUser, nil
}

func GetUsers() ([]model.User, error) {
	var users []model.User
	err := database.DB.Find(&users).Error
	if err != nil {
		return users, err
	}
	return users, nil
}

func GetUser(paramID int) (model.User, error) {
	var user model.User
	err := database.DB.First(&user, paramID).Error
	if err != nil {
		return user, err
	}
	return user, nil
}

func UpdateUser(editUser model.User, paramID int) (model.User, error) {
	var existingUser model.User

	if err := database.DB.Where("id = ?", paramID).First(&existingUser).Error; err != nil {
		return model.User{}, err
	}

	err := database.DB.Model(&existingUser).Where("id = ?", paramID).Select("Username", "Firstname", "Lastname", "Email", "ProfileImageURL").Updates(&editUser).Error
	if err != nil {
		return existingUser, err
	}

	var updatedUser model.User
	if err := database.DB.Where("id = ?", paramID).First(&updatedUser).Error; err != nil {
		return model.User{}, err
	}

	return updatedUser, nil
}

func DeleteUser(paramID int) (model.User, error) {
	var existingUser model.User
	err := database.DB.Where("id = ?", paramID).First(&existingUser).Error
	if err != nil {
		return model.User{}, err
	}

	err = database.DB.Delete(&existingUser).Error
	if err != nil {
		return model.User{}, err
	}

	return existingUser, nil
}

func Register(c *gin.Context) {

}

func Login(c *gin.Context) {

}

func JWT(c *gin.Context) {

}
