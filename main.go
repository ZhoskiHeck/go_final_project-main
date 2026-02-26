package main

import (
	"go_final_project-main/pkg/server"
	"log"
)

func main() {
	log.Println("Starting task scheduler...")

	if err := server.Start(); err != nil {
		log.Fatal("Fatal error:", err)
	}
}
