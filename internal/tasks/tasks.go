package tasks

import (
	"fmt"
	"time"

	"todo-list/internal/models"
	"todo-list/internal/storage"
)

var taskList []models.Task = []models.Task{}
var id int

func LoadTasks() error {
	// Load task json into slice
	if err := storage.LoadTaskJSON(&taskList); err != nil {
		return fmt.Errorf("tasks: could not load json data:\n %w", err)
	}

	// Get the last ID in the list
	largestID := -1
	for _, task := range taskList {
		if task.ID > largestID {
			largestID = task.ID
		}
	}

	id = largestID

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

func AddTask(title string, priority int, dueDate string) error {
	// Get the current time in UTC
	currentTime := time.Now().UTC()
	// Format the time using RFC3339, which is a profile of ISO 8601
	isoFormattedTime := currentTime.Format(time.RFC3339)

	// Create new task
	newTask := models.Task{
		ID:         getNextId(),
		Title:      title,
		Completed:  false,
		Created_At: isoFormattedTime,
		Updated_At: "",
		Priority:   priority,
		Due_Date:   dueDate,
	}

	taskList = append(taskList, newTask)

	if err := storage.SaveTaskJSON(taskList); err != nil {
		return fmt.Errorf("tasks: could not save json data:\n %w", err)
	}

	return nil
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

func getNextId() int {
	id++
	return id
}
