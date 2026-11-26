package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
)

func parseTaskID(insertedID string) (int, error) {
	id, err := strconv.Atoi(insertedID)
	if err != nil {
		return 0, err
	}

	if id <= 0 {
		return 0, errors.New("ID must be a positive number")
	}

	return id, nil
}

func loadTasks(filePath string) ([]Task, error) {
	file, err := os.ReadFile(filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []Task{}, nil
		}
		return nil, err
	}

	var tasks []Task
	if err := json.Unmarshal(file, &tasks); err != nil {
		return nil, err
	}

	if tasks == nil {
		return nil, errors.New("tasks file must contain a JSON array")
	}

	return tasks, nil
}

func saveTasks(filePath string, tasks []Task) error {
	encodedTasks, err := json.MarshalIndent(tasks, "", "\t")
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, encodedTasks, 0644)
}

func getTasksFilePath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	appDir := filepath.Join(configDir, "go-task")

	if err := os.MkdirAll(appDir, 0755); err != nil {
		return "", err
	}

	return filepath.Join(appDir, "tasks.json"), nil
}
