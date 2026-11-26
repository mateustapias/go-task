package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestParseTaskID(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectedID  int
		expectError bool
	}{
		{
			name:        "valid ID",
			input:       "42",
			expectedID:  42,
			expectError: false,
		},
		{
			name:        "negative ID",
			input:       "-5",
			expectedID:  0,
			expectError: true,
		},
		{
			name:        "zero ID",
			input:       "0",
			expectedID:  0,
			expectError: true,
		},
		{
			name:        "non-numeric string",
			input:       "abc",
			expectedID:  0,
			expectError: true,
		},
		{
			name:        "empty string",
			input:       "",
			expectedID:  0,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := parseTaskID(tt.input)

			if id != tt.expectedID {
				t.Errorf("expected %d, got %d", tt.expectedID, id)
			}

			if (err != nil) != tt.expectError {
				t.Errorf("expected error = %v, got error = %v", tt.expectError, err != nil)
			}
		})
	}
}

func TestLoadTasks(t *testing.T) {
	const FILE_NAME string = "tasks.json"

	tests := []struct {
		name          string
		fileContent   *string
		expectedTasks []Task
		expectError   bool
	}{
		{
			name:          "file does not exist",
			fileContent:   nil,
			expectedTasks: []Task{},
			expectError:   false,
		},
		{
			name:        "valid JSON",
			fileContent: stringPtr(`[{"ID":1,"Title":"Study Go","Completed":false}]`),
			expectedTasks: []Task{
				{
					ID:        1,
					Title:     "Study Go",
					Completed: false,
				},
			},
			expectError: false,
		},
		{
			name:          "invalid JSON",
			fileContent:   stringPtr("{invalid json}"),
			expectedTasks: nil,
			expectError:   true,
		},
		{
			name:          "JSON null",
			fileContent:   stringPtr("null"),
			expectedTasks: nil,
			expectError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tempDir := t.TempDir()
			filePath := filepath.Join(tempDir, FILE_NAME)

			if tt.fileContent != nil {
				err := os.WriteFile(filePath, []byte(*tt.fileContent), 0644)
				if err != nil {
					t.Fatalf("failed to create test file: %v", err)
				}
			}

			tasks, err := loadTasks(filePath)

			if !slices.Equal(tasks, tt.expectedTasks) {
				t.Errorf("expected %v, got %v", tt.expectedTasks, tasks)
			}

			if (err != nil) != tt.expectError {
				t.Errorf("expected error = %v, got error = %v", tt.expectError, err != nil)
			}
		})
	}
}

func TestSaveTasks(t *testing.T) {
	const FILE_NAME string = "tasks.json"

	tests := []struct {
		fileName    string
		name        string
		input       []Task
		expectError bool
	}{
		{
			name:        "empty slice",
			fileName:    FILE_NAME,
			input:       []Task{},
			expectError: false,
		},
		{
			name:     "slice with one task",
			fileName: FILE_NAME,
			input: []Task{
				{
					ID:        1,
					Title:     "Study Go",
					Completed: false,
				},
			},
			expectError: false,
		},
		{
			name:     "slice with multiple tasks",
			fileName: FILE_NAME,
			input: []Task{
				{
					ID:        1,
					Title:     "Study Go",
					Completed: false,
				},
				{
					ID:        2,
					Title:     "Study Structs",
					Completed: false,
				},
				{
					ID:        3,
					Title:     "Study Testing",
					Completed: false,
				},
			},
			expectError: false,
		},
		{
			name:        "invalid file path",
			fileName:    filepath.Join("nonexistent_directory", "tasks.json"),
			input:       []Task{},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tempDir := t.TempDir()
			filePath := filepath.Join(tempDir, tt.fileName)

			err := saveTasks(filePath, tt.input)

			if err != nil {
				if !tt.expectError {
					t.Fatalf("did not expect error while saving: %v", err)
				}
				return
			}

			if tt.expectError {
				t.Fatal("expected an error while saving, but got nil")
			}

			content, err := os.ReadFile(filePath)
			if err != nil {
				t.Fatalf("failed to read file: %v", err)
			}

			var loadedTasks []Task
			if err := json.Unmarshal(content, &loadedTasks); err != nil {
				t.Fatalf("failed to decode JSON: %v", err)
			}

			if !slices.Equal(loadedTasks, tt.input) {
				t.Errorf("expected %v, got %v", tt.input, loadedTasks)
			}
		})
	}
}
