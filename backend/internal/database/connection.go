package database

import (
	"fmt"
	"log"
	"os"
	"task-manager-api/internal/model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	password := os.Getenv("DB_PASS")
	dsn := "host=" + host + " user=postgres password=" + password + " dbname=task-management-database port=" + port + " sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Database Connected")

	db.AutoMigrate(
		&model.User{},
		&model.Workspace{},
		&model.Project{},
		&model.Task{},
		&model.WorkspaceMember{},
	)

	DB = db
}
