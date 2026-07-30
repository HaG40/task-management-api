package service

import (
	"errors"
	"strings"
	"task-manager-api/internal/model"
	"task-manager-api/internal/repository"

	"github.com/gin-gonic/gin"
)

func CreateUser(newUser model.User) (model.User, error) {
	var user model.User

	newUser.Username = strings.TrimSpace(newUser.Username)
	newUser.Email = strings.TrimSpace(newUser.Email)
	newUser.FirstName = strings.TrimSpace(newUser.FirstName)
	newUser.LastName = strings.TrimSpace(newUser.LastName)
	newUser.Password = strings.TrimSpace(newUser.Password)

	if newUser.Username == "" || newUser.Email == "" || newUser.FirstName == "" || newUser.LastName == "" || newUser.Password == "" {
		return user, errors.New("All requirements data must be filled")
	}

	user, err := repository.CreateUser(newUser)
	if err != nil {
		return user, err
	}

	return user, nil
}

func GetUsers() ([]model.User, error) {
	var users []model.User
	users, err := repository.GetUsers()
	if err != nil {
		return users, err
	}
	return users, nil
}

func GetUser(paramID int) (model.User, error) {
	var user model.User
	user, err := repository.GetUser(paramID)
	if err != nil {
		return user, err
	}
	return user, nil
}

func UpdateUser(editUser model.User, paramID int) (model.User, error) {
	editUser.Username = strings.TrimSpace(editUser.Username)
	editUser.Email = strings.TrimSpace(editUser.Email)
	editUser.FirstName = strings.TrimSpace(editUser.FirstName)
	editUser.LastName = strings.TrimSpace(editUser.LastName)
	editUser.ProfileImageURL = strings.TrimSpace(editUser.ProfileImageURL)

	var user model.User
	user, err := repository.UpdateUser(editUser, paramID)
	if err != nil {
		return user, err
	}
	return user, nil
}

func DeleteUser(paramID int) (model.User, error) {
	deletedUser, err := repository.DeleteUser(paramID)
	if err != nil {
		return deletedUser, err
	}
	return deletedUser, nil
}

func Register(c *gin.Context) {

}

func Login(c *gin.Context) {

}

func JWT(c *gin.Context) {

}
