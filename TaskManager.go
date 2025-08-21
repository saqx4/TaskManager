package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Task struct {
	ID       int
	Name     string
	Complete bool
}

var tasks []Task
var currentID int

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Task Manager ===")
		fmt.Println("1. Add Task")
		fmt.Println("2. View Tasks")
		fmt.Println("3. Mark Task as Complete")
		fmt.Println("4. Delete Task")
		fmt.Println("5. Exit")
		fmt.Print("Choose an option: ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		
		switch input {
		case "1":
			addTask(reader)
		case "2":
			viewTasks()
		case "3":
			markComplete(reader)
		case "4":
			deleteTask(reader)
		case "5":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}

func addTask(reader *bufio.Reader) {
	fmt.Print("Enter task name: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)
	
	currentID++
	task := Task{
		ID:       currentID,
		Name:     name,
		Complete: false,
	}

	tasks = append(tasks, task)
	fmt.Printf("Task added with ID %d\n", currentID)
}

func viewTasks() {
	if len(tasks) == 0 {
		fmt.Println("No tasks available.")
		return
	}
	
	fmt.Println("\nYour Tasks: ")
	for _, task := range tasks {
		status := "Incomplete"
		if task.Complete {
			status = "Complete"
		}
		fmt.Printf("%d. [%s] %s\n", task.ID, status, task.Name)
	}
}

func markComplete(reader *bufio.Reader) {
	fmt.Print("Enter task ID to mark as complete: ")
	idInput, _ := reader.ReadString('\n')
	idInput = strings.TrimSpace(idInput)

	id, err := strconv.Atoi(idInput)
	if err != nil {
		fmt.Println("Invalid ID format")
		return
	}

	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Complete = true
			fmt.Printf("Task %d marked as complete.\n", id)
			return
		}
	}
	fmt.Printf("Task with ID %d not found.\n", id)
}

func deleteTask(reader *bufio.Reader) {
	fmt.Print("Enter task ID to delete: ")
	idInput, _ := reader.ReadString('\n')
	idInput = strings.TrimSpace(idInput)

	id, err := strconv.Atoi(idInput)
	if err != nil {
		fmt.Println("Invalid ID format")
		return
	}

	for i, task := range tasks {
		if task.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			fmt.Printf("Task %d deleted.\n", id)
			return
		}
	}
	fmt.Printf("Task with ID %d not found.\n", id)
}
