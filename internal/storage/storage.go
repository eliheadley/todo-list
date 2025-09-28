package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"todo-list/internal/models"
)

var filePath string = "./data/tasks.json"

func LoadTaskJSON(tasks *[]models.Task) error {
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

func getFilepath() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	dir := filepath.Dir(cwd)
	return filepath.Join(dir, "..", "..", "data", "tasks.json"), nil
}
