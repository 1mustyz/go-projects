package main

import (
	"log"

	"task-manager-api/internal/server"
)

func main() {
	srv := server.NewServer(":8080")

	log.Println("Starting Task Manager API...")
	log.Printf("Starting HTTP server on %s", srv.Addr)

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
