package main

import (
	"fmt"
	"os"
	"strings"
)

type Task struct {
	ID        int
	Title     string
	Completed bool
}

type Command string

const (
	CommandAdd    Command = "add"
	CommandList   Command = "list"
	CommandDone   Command = "done"
	CommandRemove Command = "remove"
)

func main() {
	fmt.Println("##########################")
	fmt.Println("### TODO CLI STARTED ###")
	fmt.Print("########################## \n\n")

	filePath, err := getTasksFilePath()
	if err != nil {
		fmt.Println("Error getting data path:", err)
		os.Exit(1)
	}

	tasks, err := loadTasks(filePath)
	if err != nil {
		fmt.Println("[ERR] Error loading tasks:", err)
		return
	}

	argsLen := len(os.Args)
	if argsLen < 2 {
		fmt.Println("No command provided.")
		return
	}

	command := Command(os.Args[1])

	switch command {
	case CommandAdd:
		if argsLen < 3 {
			fmt.Println("No task provided.")
			return
		}

		taskTitle := strings.TrimSpace(strings.Join(os.Args[2:], " "))

		if taskTitle == "" {
			fmt.Println("Task title cannot be empty.")
			return
		}

		nextID := 1
		for _, task := range tasks {
			if task.ID >= nextID {
				nextID = task.ID + 1
			}
		}

		task := Task{ID: nextID, Title: taskTitle}
		tasks = append(tasks, task)

		err = saveTasks(filePath, tasks)
		if err != nil {
			fmt.Println("[ERR] Error saving tasks:", err)
			return
		}

		fmt.Printf("Task \"%s\" added!\n", task.Title)

	case CommandDone:
		if argsLen < 3 {
			fmt.Println("No task provided.")
			return
		}

		insertedID := os.Args[2]
		id, err := parseTaskID(insertedID)
		if err != nil {
			fmt.Println("[ERR] Invalid ID:", err)
			return
		}

		for i, task := range tasks {
			if task.ID == id {
				if tasks[i].Completed {
					fmt.Printf("Task \"%s\" is already completed.\n", tasks[i].Title)
					return
				}

				tasks[i].Completed = true

				err = saveTasks(filePath, tasks)
				if err != nil {
					fmt.Println("[ERR] Error saving tasks:", err)
					return
				}

				fmt.Printf("Task \"%s\" completed!\n", tasks[i].Title)
				return
			}
		}

		fmt.Printf("[ERR] Task with ID %d not found!\n", id)
		fmt.Println("Available IDs:")
		for _, task := range tasks {
			fmt.Println(task.ID, task.Title, task.Completed)
		}

	case CommandRemove:
		if argsLen < 3 {
			fmt.Println("No task provided.")
			return
		}

		insertedID := os.Args[2]
		id, err := parseTaskID(insertedID)
		if err != nil {
			fmt.Println("[ERR] Invalid ID:", err)
			return
		}

		for i, task := range tasks {
			if task.ID == id {
				selectedTaskTitle := task.Title
				tasks = append(tasks[:i], tasks[i+1:]...)

				err = saveTasks(filePath, tasks)
				if err != nil {
					fmt.Println("[ERR] Error saving tasks:", err)
					return
				}

				fmt.Printf("Task \"%s\" removed!\n", selectedTaskTitle)
				return
			}
		}

		fmt.Printf("[ERR] Task with ID %d not found!\n", id)
		fmt.Println("Available IDs:")
		for _, task := range tasks {
			fmt.Println(task.ID, task.Title, task.Completed)
		}

	case CommandList:
		if len(tasks) == 0 {
			fmt.Println("No tasks registered.")
			return
		}

		for _, task := range tasks {
			fmt.Println(task.ID, task.Title, task.Completed)
		}

	default:
		fmt.Println("Unrecognized command.")
	}
}
