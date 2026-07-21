package model

import (
	"time"

	"gorm.io/gorm"
)

type TaskStatus int

const (
	Todo TaskStatus = iota
	InProgress
	Done
)

type Priority int

const (
	Low Priority = iota
	Medium
	High
	Urgent
)

type Task struct {
	gorm.Model
	ProjectID   uint
	AssigneeID  uint
	Title       string
	Description string
	Status      TaskStatus
	Priority    Priority
	DueDate     time.Time
}
