package main

import (
	"fmt"
	"os"
)

type Task struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
	Priority    string `json:"priority"`
}

func main() {
	data := []byte("Hello, Go!")

	err := os.WriteFile("example.txt", data, 0644)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("File saved successfully")

	data1, err := os.ReadFile("example.txt")

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(string(data1))

}
