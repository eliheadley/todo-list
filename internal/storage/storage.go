package storage

import (
	"encoding/json"
	"fmt"
	"os"

	"todo-list/internal/models"
)

var filePath = "../../data/tasks.json"

func LoadTaskJSON(tasks *[]models.Task) error {
	jsonBytes, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("storage: could not read from tasks.json: %w", err)
	}

	err = json.Unmarshal(jsonBytes, tasks)
	if err != nil {
		return fmt.Errorf("storage: could not unmarshal json: %w", err)
	}

	return nil
}

func SaveTaskJSON(tasks []models.Task) error {
	data, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		return fmt.Errorf("storage: could not marshal json: %w", err)
	}

	return os.WriteFile(filePath, data, 0664)
}
