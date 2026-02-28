package service

import (
	"encoding/json"
	"fmt"
	"labo1/tasks"
	"os"
	"time"
)

type MapService struct {
	Tasksmap map[int]tasks.Task
}

func NewMapService() MapService {
	return MapService{
		Tasksmap: make(map[int]tasks.Task),
	}
}

func CopyMapToFile(m map[int]tasks.Task) {
	datajson, err := json.Marshal(m)
	if err != nil {
		panic(err)
	}
	err = os.WriteFile("tasks.json", datajson, 0644)
	if err != nil {
		panic(err)
	}
}

func (m MapService) GetMap() map[int]tasks.Task {
	return m.Tasksmap
}

func (m MapService) DeleteTask(id int) {
	if _, ok := m.Tasksmap[id]; !ok {
		fmt.Fprintf(os.Stdout, "Попытка удалить несуществующую задачу (id: %d).", id)
		return
	}
	delete(m.Tasksmap, id)
	CopyMapToFile(m.Tasksmap)
}

func (m MapService) MarkTaskStatus(id int, status int) {
	value, ok := m.Tasksmap[id]
	if !ok {
		fmt.Fprintf(os.Stdout, "Попытка изменить статус несуществующей (id: %d) задачи.", id)
		return
	}
	value.Status = status
	value.UpdatedAt = time.Now().Format("02.01.2006 15:04")
	m.Tasksmap[id] = value
	CopyMapToFile(m.Tasksmap)
}

func (m MapService) GetTasksByStatus(status int) map[int]tasks.Task {
	mapTasksByStatus := make(map[int]tasks.Task)
	for k, v := range m.Tasksmap {
		if v.Status == status {
			mapTasksByStatus[k] = v
		}
	}
	return mapTasksByStatus
}

func (m MapService) UpdateTaskDescription(id int, desc string) {
	task, ok := m.Tasksmap[id]
	if !ok {
		fmt.Fprintf(os.Stdin, "Попытка изменить описание несуществующей (id: %d) задачи.", id)
		return
	}
	task.Description = desc
	task.UpdatedAt = time.Now().Format("02.01.2006 15:04")
	m.Tasksmap[id] = task
	CopyMapToFile(m.Tasksmap)
}

func (m MapService) AddTask(t tasks.Task) {
	m.Tasksmap[t.Id] = t
	CopyMapToFile(m.Tasksmap)
}
