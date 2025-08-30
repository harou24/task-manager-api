package main

import (
	"fmt"
	"os"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	adminPassword := os.Getenv("ADMIN_PASSWORD")
	if adminPassword == "" {
		fmt.Fprintln(os.Stderr, "Error: ADMIN_PASSWORD not set")
		os.Exit(1)
	}
	workerPassword := os.Getenv("WORKER_PASSWORD")
	if workerPassword == "" {
		fmt.Fprintln(os.Stderr, "Error: WORKER_PASSWORD not set")
		os.Exit(1)
	}

	adminHash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error generating admin hash:", err)
		os.Exit(1)
	}
	fmt.Println("Admin hash:", string(adminHash))

	workerHash, err := bcrypt.GenerateFromPassword([]byte(workerPassword), bcrypt.DefaultCost)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error generating worker hash:", err)
		os.Exit(1)
	}
	fmt.Println("Worker hash:", string(workerHash))
}
