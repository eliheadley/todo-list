package tasks

import (
	"fmt"

	"todo-list/internal/models"
	"todo-list/internal/storage"
)

var taskList []models.Task = []models.Task{}

func LoadTasks() error {
	if err := storage.LoadTaskJSON(&taskList); err != nil {
		return fmt.Errorf("storage: could not read from tasks.json: %w", err)
	}
	return nil
}

func PrintTasks() {
	for _, task := range taskList {
		var isComplete string
		if task.Completed {
			isComplete = "[x]"
		} else {
			isComplete = "[ ]"
		}

		fmt.Printf("%d. %v %v\n", task.ID, isComplete, task.Title)
	}
}

func AddTask() {

}

func UpdateTask() {

}

func DeleteTask() {

}

func MarkDone() {

}

func MarkUndone() {

}

func ClearCompleted() {

}
