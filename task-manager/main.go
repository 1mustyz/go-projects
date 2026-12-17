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
		return "", nil, errors.New("No commad passed")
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

func main() {
	command, arguments, err := ParseCommand(os.Args)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Command:", command)

	if command == "add" {
		err = HandleAdd(arguments)
	} else if command == "complete" {
		err = HandleComplete(arguments)
	} else {
		fmt.Println("Unknown command:", command)
		return
	}

	if err != nil {
		fmt.Println("Error:", err)
	}
}
