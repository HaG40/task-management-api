package model

import (
	"time"

	"gorm.io/gorm"
)

type Task struct {
	gorm.Model
	ProjectID   uint       `json:"project_id" gorm:"not null"`
	Project     Project    `json:"project" gorm:"foreignKey:ProjectID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	AssigneeID  uint       `json:"assignee_id" gorm:"not null"`
	Assignee    User       `json:"assignee" gorm:"foreignKey:AssigneeID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Title       string     `json:"title" gorm:"not null"`
	Description string     `json:"description"`
	Status      TaskStatus `json:"status" gorm:"default:0"`
	Priority    Priority   `json:"priority"`
	DueDate     time.Time  `json:"due_date"`
}
