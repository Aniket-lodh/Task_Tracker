package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"

	"google.golang.org/protobuf/types/known/timestamppb"
)

// For reference I read https://abhinavg.net/2022/08/13/flag-subcommand/

type Task struct {
	Id          int64  `json:"id"`
	Description string `json:"description"`
	Status      string `json:"status"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   *int64 `json:"updated_at"` // A pointer approach to mark updatedAt field optional and this way we can save nil value.
}

func add(args []string) {
	var tasks []Task
	description := args[0]
	taskId := timestamppb.Now().Seconds
	createdAt := timestamppb.Now().Seconds
	fileExists := FileExists("./tasks.json")

	if fileExists {
		// Steps to complete Add operation.
		// 1. Check and read tasks.json file.
		// 2. If file is present then read and append the new task at the end.
		// 3. After that write the new changes back to the file and save.
		byteSlicedData, err := os.ReadFile("./tasks.json")
		if err != nil {
			log.Fatalln("Failed to read tasks.")
		}
		if err := json.Unmarshal(byteSlicedData, &tasks); err != nil {
			log.Fatalln("Failed to unmarshal byte slice to tasks.")
		}
	}

	task := Task{
		Id:          taskId,
		Description: description,
		Status:      "todo",
		CreatedAt:   createdAt,
		UpdatedAt:   nil,
	}
	tasks = append(tasks, task)

	// Converting the struct data to byteslice so that we can write it to the file.
	marshaledByteSlicedData, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		log.Fatalln("Couldnot convert file to byte slice.")
	}
	if err := os.WriteFile("./tasks.json", marshaledByteSlicedData, 0644); err != nil {
		log.Fatalln("Failed to save task to the file, please try again later.")
	}

	fmt.Printf("Task added successfully (ID: %d)\n", taskId)

}

func update(args []string) {
	if len(args) != 2 {
		log.Fatalln("Please specify task Id and description.")
	}
	taskId, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		log.Fatalln("Invalid task ID.")
	}
	description := args[1]

	if !FileExists("./tasks.json") {
		log.Fatalln("No tasks list found, please create one first.")
	}

	var tasks []Task
	byteSlicedData, err := os.ReadFile("./tasks.json")
	if err != nil {
		log.Fatalln("Failed to read tasks.")
	}

	if err := json.Unmarshal(byteSlicedData, &tasks); err != nil {
		log.Fatalln("Failed to parse tasks.")
	}
	// Now we loop through tasks list and try to find the task with its ID.
	var updated bool = false
	for i := range tasks {
		if tasks[i].Id == taskId {
			// We are updating the actual task using index not a copy of the task.
			tasks[i].Description = description
			tasks[i].UpdatedAt = &timestamppb.Now().Seconds

			updated = true
			break
		}
	}
	if !updated {
		log.Fatalln("No tasks found.")
	}

	marshaledByteSlicedData, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		log.Fatalln("Failed to serialize tasks.")
	}
	if err := os.WriteFile("./tasks.json", marshaledByteSlicedData, 0644); err != nil {
		log.Fatalln("Failed to save tasks.")
	}
	fmt.Printf("Task %d updated successfully\n", taskId)
}

func delete(args []string) {
	if len(args) != 1 {
		log.Fatalln("Please specify only task id to delete.")
	}
	taskId, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		log.Fatalln("Invalid task ID.")
	}

	if !FileExists("./tasks.json") {
		log.Fatalln("No tasks list found, please create one first.")
	}

	var tasks []Task
	byteSlicedData, err := os.ReadFile("./tasks.json")
	if err != nil {
		log.Fatalln("Failed to read tasks.")
	}

	if err := json.Unmarshal(byteSlicedData, &tasks); err != nil {
		log.Fatalln("Failed to parse tasks.")
	}
	// Now we loop through tasks list and try to find the task with its ID.
	var deleted bool = false
	var new_tasks []Task
	for i := range tasks {
		if tasks[i].Id == taskId {
			deleted = true
		} else {
			task := tasks[i]
			new_tasks = append(new_tasks, task)
		}
	}
	if !deleted {
		log.Fatalln("No tasks found.")
	}
	// Converting the struct data to byteslice so that we can write it to the file.
	marshaledByteSlicedData, err := json.MarshalIndent(new_tasks, "", " ")
	if err != nil {
		log.Fatalln("Couldnot convert file to byte slice.")
	}
	if err := os.WriteFile("./tasks.json", marshaledByteSlicedData, 0644); err != nil {
		log.Fatalln("Failed to save task to the file, please try again later.")
	}
}

func markInProgress(args []string) {
	if len(args) != 1 {
		log.Fatalln("Please specify only task id to delete.")
	}
	taskId, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		log.Fatalln("Invalid task ID.")
	}

	if !FileExists("./tasks.json") {
		log.Fatalln("No tasks list found, please create one first.")
	}

	var tasks []Task
	byteSlicedData, err := os.ReadFile("./tasks.json")
	if err != nil {
		log.Fatalln("Failed to read tasks.")
	}

	if err := json.Unmarshal(byteSlicedData, &tasks); err != nil {
		log.Fatalln("Failed to parse tasks.")
	}
	// Now we loop through tasks list and try to find the task with its ID.
	var updated bool = false
	for i := range tasks {
		if tasks[i].Id == taskId {
			// We are updating the actual task using index not a copy of the task.
			if tasks[i].Status == "done" {
				log.Fatalln("Task is already completed.")
			}

			tasks[i].Status = "in-progress"
			tasks[i].UpdatedAt = &timestamppb.Now().Seconds

			updated = true
			break
		}
	}
	if !updated {
		log.Fatalln("No tasks found.")
	}

	marshaledByteSlicedData, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		log.Fatalln("Failed to serialize tasks.")
	}
	if err := os.WriteFile("./tasks.json", marshaledByteSlicedData, 0644); err != nil {
		log.Fatalln("Failed to save tasks.")
	}
}

func markDone(args []string) {
	if len(args) != 1 {
		log.Fatalln("Please specify only task id to delete.")
	}
	taskId, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		log.Fatalln("Invalid task ID.")
	}

	if !FileExists("./tasks.json") {
		log.Fatalln("No tasks list found, please create one first.")
	}

	var tasks []Task
	byteSlicedData, err := os.ReadFile("./tasks.json")
	if err != nil {
		log.Fatalln("Failed to read tasks.")
	}

	if err := json.Unmarshal(byteSlicedData, &tasks); err != nil {
		log.Fatalln("Failed to parse tasks.")
	}
	// Now we loop through tasks list and try to find the task with its ID.
	var updated bool = false
	for i := range tasks {
		if tasks[i].Id == taskId {
			// We are updating the actual task using index not a copy of the task.
			tasks[i].Status = "done"
			tasks[i].UpdatedAt = &timestamppb.Now().Seconds

			updated = true
			break
		}
	}
	if !updated {
		log.Fatalln("No tasks found.")
	}

	marshaledByteSlicedData, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		log.Fatalln("Failed to serialize tasks.")
	}
	if err := os.WriteFile("./tasks.json", marshaledByteSlicedData, 0644); err != nil {
		log.Fatalln("Failed to save tasks.")
	}
}

func listTodo(status string) {
	if !FileExists("./tasks.json") {
		log.Fatalln("No tasks list found, please create one first.")
	}

	var tasks []Task
	byteSlicedData, err := os.ReadFile("./tasks.json")
	if err != nil {
		log.Fatalln("Failed to read tasks.")
	}

	if err := json.Unmarshal(byteSlicedData, &tasks); err != nil {
		log.Fatalln("Failed to parse tasks.")
	}
	// Now we loop through tasks list and filter them by todo status..
	var new_tasks []Task
	for i := range tasks {
		if status != "" {
			if tasks[i].Status == status {
				new_tasks = append(new_tasks, tasks[i])
				continue
			}
		} else {
			new_tasks = append(new_tasks, tasks[i])
		}
	}
	// Converting the struct data to byteslice so that we can print it in terminal.
	marshaledByteSlicedData, err := json.MarshalIndent(new_tasks, "", " ")
	if err != nil {
		log.Fatalln("Couldnot convert file to byte slice.")
	}
	fmt.Println(string(marshaledByteSlicedData))
}

func list(args []string) {
	if len(args) > 0 && len(args) != 1 {
		log.Fatalln("Please specify either 'done' or 'todo' or 'in-progress' one at a time.")
	}
	if len(args) == 1 {
		switch args[0] {
		case "todo":
			listTodo("todo")
		case "done":
			listTodo("done")
		case "in-progress":
			listTodo("in-progress")
		default:
			log.Fatalln("Please specify either 'done' or 'todo' or 'in-progress' one at a time.")
		}
	} else {
		listTodo("")

	}

}

func main() {
	// Parsing arguments
	flag.Parse()
	args := flag.Args()
	if len(args) == 0 {
		log.Fatalln("Please specify a command.")
	}
	cmd := args[0]
	switch cmd {
	case "add":
		add(args[1:])
	case "update":
		update(args[1:])
	case "delete":
		delete(args[1:])
	case "mark-in-progress":
		markInProgress(args[1:])
	case "mark-done":
		markDone(args[1:])
	case "list":
		list(args[1:])
	default:
		log.Fatalf("Unrecognized command %q. Command must be one of: add, update, delete, list, mark-in-progress, mark-done", cmd)
	}
}
