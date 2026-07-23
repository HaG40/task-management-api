package model

type Role int

const (
	RoleOwner Role = iota
	RoleAdmin
	RoleUser
	Viewer
)

type ProjectStatus int

const (
	Active ProjectStatus = iota
	Archived
	Completed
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
