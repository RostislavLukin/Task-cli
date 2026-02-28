package tasks

import (
	"time"
)

var ID int = 1

type Task struct {
	Description string `json:"description"`
	Id          int    `json:"id"`
	Status      int    `json:"status"`
	CreatedAt   string `json:"crated_at"`
	UpdatedAt   string `json:"updated_at"`
}

func NewTask(d string) Task {
	defer func() {
		ID++
	}()
	return Task{
		Description: d,
		Id:          ID,
		Status:      0,
		CreatedAt:   time.Now().Format("02.01.2006 15:04"),
		UpdatedAt:   "-",
	}
}
