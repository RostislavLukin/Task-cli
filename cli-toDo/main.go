package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"labo1/service"
	"labo1/tasks"
	"os"
	"strconv"
	"strings"
)

var help string = `# Adding a new task
task-cli add "Buy groceries"
# Output: Task added successfully (ID: 1)

# Updating and deleting tasks
task-cli update 1 "Buy groceries and cook dinner"
task-cli delete 1

# Marking a task as in progress or done
task-cli mark-in-progress 1
task-cli mark-done 1

# Listing all tasks
task-cli list

# Listing tasks by status
task-cli list done
task-cli list todo
task-cli list in-progress`

func AtoI(s []string) int {
	id, err := strconv.Atoi(s[2])
	if err != nil {
		fmt.Println(err)
		fmt.Println(help)
		return 0
	}
	return id
}

func ElemsToString(words []string, start int) string {
	var oneStr string
	for i := start; i <= len(words)-1; i++ {
		oneStr += words[i]
		if i != len(words)-1 {
			oneStr += " "
		}
	}
	return oneStr
}

func PrintMap(m map[int]tasks.Task) {
	for _, v := range m {
		fmt.Fprintf(os.Stdin, "Task: %s, status: %d, created: %s, id: %d, updated: %s.\n", v.Description, v.Status, v.CreatedAt, v.Id, v.UpdatedAt)
	}
}

func main() {
	mapService := service.NewMapService()
	scanner := bufio.NewScanner(os.Stdin)
	file, err := os.ReadFile("tasks.json")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
		} else {
			panic(err)
		}
	} else {
		err = json.Unmarshal(file, &mapService.Tasksmap)
		if err != nil {
			panic(err)
		}
	}

	for {
		scanner.Scan()
		text := scanner.Text()
		words := strings.Fields(text)

		switch len(words) {
		case 0:
			fmt.Println("Вы ничего не ввели")
		case 1:
			fmt.Println(help)
		case 2:
			if words[0] == "task-cli" && words[1] == "list" {
				PrintMap(mapService.GetMap())
			} else {
				fmt.Println(help)
			}
		case 3:
			if words[0] == "task-cli" && words[1] == "delete" {
				if id := AtoI(words); id != 0 {
					mapService.DeleteTask(id)
				}
			} else if words[0] == "task-cli" && words[1] == "mark-in-progress" {
				if id := AtoI(words); id != 0 {
					mapService.MarkTaskStatus(id, 1)
				}
			} else if words[0] == "task-cli" && words[1] == "mark-done" {
				if id := AtoI(words); id != 0 {
					mapService.MarkTaskStatus(id, 2)
				}
			} else if words[0] == "task-cli" && words[1] == "list" {
				switch words[2] {
				case "done":
					PrintMap(mapService.GetTasksByStatus(2))
				case "todo":
					PrintMap(mapService.GetTasksByStatus(0))
				case "in-progress":
					PrintMap(mapService.GetTasksByStatus(1))
				}
			} else if words[1] == "add" {
				newTask := tasks.NewTask(words[2])
				mapService.AddTask(newTask)
				fmt.Fprintf(os.Stdout, "Задача (id: %d) успешно добавлена.\n", newTask.Id)
			} else {
				fmt.Println(help)
			}
		default:
			if words[0] == "task-cli" && words[1] == "update" {
				if id := AtoI(words); id != 0 {
					description := ElemsToString(words, 3)
					mapService.UpdateTaskDescription(id, description)
				}
			} else if words[0] == "task-cli" && words[1] == "add" {
				description := ElemsToString(words, 2)
				newTask := tasks.NewTask(description)
				mapService.AddTask(newTask)
				fmt.Fprintf(os.Stdout, "Задача (id: %d) успешно добавлена.\n", newTask.Id)
			} else {
				fmt.Println(help)
			}
		}
	}
}
