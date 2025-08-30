package models

import "time"

type User struct {
	ID                int
	Username          string
	PasswordHash      string
	Role              string
	Capacity          int
	AvailableCapacity int
}

type Task struct {
	ID         int
	Priority   int
	Status     string
	AssignedTo int
	CreatedAt  time.Time
	Result     string
}

type TaskFilters struct {
	Status     string
	AssignedTo int
	Priority   int
}
