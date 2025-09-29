package storage

import (
	"encoding/json"
	"fmt"
	"os"

	"todo-list/internal/models"
)

var filePath string = "./data/tasks.json"

func fileExists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil || !os.IsNotExist(err)
}

func LoadTaskJSON(tasks *[]models.Task) error {
	//Create file if it does not exist
	if !fileExists(filePath) {
		f, err := os.Create(filePath)
		if err != nil {
			return fmt.Errorf("storage: could not create tasks.json file:\n %w", err)
		}
		defer f.Close()

		*tasks = []models.Task{}
		return nil
	}

	jsonBytes, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("storage: could not read from tasks.json:\n %w", err)
	}

	err = json.Unmarshal(jsonBytes, tasks)
	if err != nil {
		return fmt.Errorf("storage: could not unmarshal json:\n %w", err)
	}

	return nil
}

func SaveTaskJSON(tasks []models.Task) error {
	data, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		return fmt.Errorf("storage: could not marshal json:\n %w", err)
	}

	return os.WriteFile(filePath, data, 0664)
}
