package tasks

import (
	"fmt"
	"log"
	"time"

	"todo-list/internal/models"
	"todo-list/internal/storage"
)

var taskList []models.Task = []models.Task{}

func init() {
	// Load task json into slice
	if err := storage.LoadTaskJSON(&taskList); err != nil {
		log.Fatal(err)
	}
}

func PrintTasks() {
	if len(taskList) == 0 {
		fmt.Println("There are currently no tasks")
	}

	for i, task := range taskList {
		var isComplete string
		if task.Completed {
			isComplete = "[x]"
		} else {
			isComplete = "[ ]"
		}

		fmt.Printf("%d. %v %v\n", i+1, isComplete, task.Title)
	}
}

func AddTask(title string, priority int, dueDate string) error {
	// Get the current time in UTC
	currentTime := time.Now()
	// Format the time using RFC3339, which is a profile of ISO 8601
	isoFormattedTime := currentTime.Format(time.RFC3339)

	if priority < 1 {
		priority = 1
	}

	// Create new task
	newTask := models.Task{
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

func UpdateTask(idx int, title string, priority int, dueDate string) error {
	idx--
	if idx < 0 || idx >= len(taskList) {
		fmt.Print("Invalid task number")
		return nil
	}

	// Update fields on struct
	var isUpdated bool = false
	if title != "" {
		taskList[idx].Title = title
		isUpdated = true
	}
	if priority < 1 {
		taskList[idx].Priority = priority
		isUpdated = true
	}
	if dueDate != "" {
		taskList[idx].Due_Date = dueDate
		isUpdated = true
	}

	// Only save the json if the list has been updated
	if !isUpdated {
		return nil
	}

	// Save updated list
	if err := storage.SaveTaskJSON(taskList); err != nil {
		return fmt.Errorf("tasks: could not save json data:\n %w", err)
	}
	return nil

}

func DeleteTask(idx int) error {
	idx--
	if idx < 0 || idx >= len(taskList) {
		fmt.Print("Invalid task number")
		return nil
	}

	taskList = append(taskList[:idx], taskList[idx+1:]...)

	if err := storage.SaveTaskJSON(taskList); err != nil {
		return fmt.Errorf("tasks: could not save json data:\n %w", err)
	}

	return nil
}

func MarkDone(idx int) error {
	idx--
	if idx < 0 || idx >= len(taskList) {
		fmt.Print("Invalid task number")
		return nil
	}

	taskList[idx].Completed = true

	if err := storage.SaveTaskJSON(taskList); err != nil {
		return fmt.Errorf("tasks: could not save json data:\n %w", err)
	}

	return nil
}

func MarkUndone(idx int) error {
	idx--
	if idx < 0 || idx >= len(taskList) {
		fmt.Print("Invalid task number")
		return nil
	}

	taskList[idx].Completed = false

	if err := storage.SaveTaskJSON(taskList); err != nil {
		return fmt.Errorf("tasks: could not save json data:\n %w", err)
	}

	return nil
}

func ClearCompleted() error {
	// Keep all incomplete tasks
	var filtered []models.Task
	for _, task := range taskList {
		if !task.Completed {
			filtered = append(filtered, task)
		}
	}
	taskList = filtered

	if err := storage.SaveTaskJSON(taskList); err != nil {
		return fmt.Errorf("tasks: could not save json data:\n %w", err)
	}

	return nil
}

func PrintTaskInfo(idx int) {
	idx--
	if idx < 0 || idx >= len(taskList) {
		fmt.Print("Invalid task number")
		return
	}

	task := taskList[idx]
	fmt.Printf(
		"Task #%d info:\n - title: %v\n - completed: %v\n - created_at: %v\n - updated_at: %v\n - priority: %d\n  - due_date: %v\n",
		idx+1,
		task.Title,
		task.Completed,
		task.Created_At,
		task.Updated_At,
		task.Priority,
		task.Due_Date,
	)

}
