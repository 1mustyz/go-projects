package main

import (
	"fmt"
	"strings"
)

type Task struct {
	ID          int
	Title       string
	Description string
	Completed   bool
	Priority    string
}

func main() {
	s := []int{1, 2, 3, 4, 5}
	t := s

	t[0] = 7

	fmt.Println(s)
	fmt.Println(t)

	task := Task{
		ID:        1,
		Title:     "Learn Go",
		Completed: false,
	}

	anotherTask := task

	anotherTask.Completed = true

	str := strings.TrimSpace("fjfjfj")

	fmt.Println(len(str))

}
