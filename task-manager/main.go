package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func ParseCommand(args []string) (string, []string, error) {
	// Your implementation

	if len(args) < 2 {
		return "", nil, errors.New("no command provided")
	}

	command := args[1]
	arguments := args[2:]

	return command, arguments, nil

}

func ParseTaskID(value string) (int, error) {
	id, err := strconv.Atoi(value)

	if err != nil {
		return 0, fmt.Errorf("invalid task ID %q: %w", value, err)
	}

	if id < 1 {
		return 0, errors.New("task ID must be a positive integer")
	}

	return id, nil
}

func HandleAdd(args []string) error {

	if len(args) != 3 {
		return errors.New(
			"usage: add <title> <description> <priority>",
		)
	}
	title := args[0]
	description := args[1]
	priority := args[2]

	fmt.Println("Title:", title)
	fmt.Println("Description:", description)
	fmt.Println("Priority:", priority)

	return nil

}

func HandleComplete(args []string) error {

	if len(args) != 1 {
		return errors.New("usage: complete <id>")
	}

	id, err := ParseTaskID(args[0])
	if err != nil {
		return err
	}

	fmt.Println("ID: ", id)

	return nil
}

func HandleDelete(args []string) error {

	if len(args) != 1 {
		return errors.New("usage: delete <id>")
	}

	id, err := ParseTaskID(args[0])
	if err != nil {
		return err
	}

	fmt.Println("Delete ID: ", id)

	return nil
}

func HandleUncomplete(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: uncomplete <id>")
	}

	id, err := ParseTaskID(args[0])
	if err != nil {
		return err
	}

	fmt.Println("Uncomplete ID: ", id)

	return nil
}

func HandleStats(args []string) error {
	if len(args) != 0 {
		return errors.New("usage: stats")
	}

	fmt.Println("Displaying task statistics")

	return nil
}

func HandleList(args []string) error {
	if len(args) != 0 {
		return errors.New("usage: list")
	}

	fmt.Println("Listing all tasks")

	return nil
}

func HandleHelp(args []string) error {
	if len(args) > 1 {
		return errors.New("usage: zero arg required")
	}

	fmt.Println(`Task Manager CLI

Available commands:

  add <title> <description> <priority>
  list
  complete <id>
  uncomplete <id>
  delete <id>
  stats
  help`)

	return nil
}

func ExecuteCommand(command string, args []string) error {
	switch command {
	case "add":
		return HandleAdd(args)

	case "complete":
		return HandleComplete(args)

	case "delete":
		return HandleDelete(args)

	case "uncomplete":
		return HandleUncomplete(args)

	case "stats":
		return HandleStats(args)
	case "help":
		return HandleHelp(args)
	default:
		return fmt.Errorf("unknown command: %s", command)
	}
}

func main() {
	command, arguments, err := ParseCommand(os.Args)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	if err := ExecuteCommand(command, arguments); err != nil {
		fmt.Println("Error:", err)
	}
}
