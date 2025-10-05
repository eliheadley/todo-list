package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"todo-list/internal/models"
)

func getFilePath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	appDir := filepath.Join(configDir, "todo-list-cli")

	if err := os.MkdirAll(appDir, os.ModePerm); err != nil {
		return "", err
	}

	filePath := filepath.Join(appDir, "tasks.json")

	return filePath, nil
}

func fileExists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil || !os.IsNotExist(err)
}

func createFileIfNotExits(filePath string) error {
	// Check if file exists
	if !fileExists(filePath) {
		tasks := []models.Task{}

		data, err := json.MarshalIndent(tasks, "", " ")
		if err != nil {
			return err
		}

		return os.WriteFile(filePath, data, 0664)
	}

	return nil
}

func LoadTaskJSON(tasks *[]models.Task) error {
	filePath, err := getFilePath()
	if err != nil {
		return fmt.Errorf("storage: could make filepath for tasks.json:\n %w", err)
	}

	// Create file if it doesn't exist
	err = createFileIfNotExits(filePath)
	if err != nil {
		return fmt.Errorf("storage: could not create tasks.json file:\n %w", err)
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
	filePath, err := getFilePath()
	if err != nil {
		return fmt.Errorf("storage: could make filepath for tasks.json:\n %w", err)
	}

	data, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		return fmt.Errorf("storage: could not marshal json:\n %w", err)
	}

	return os.WriteFile(filePath, data, 0664)
}
