package main

import (
	"fmt"
	"log"
	"os"

	"github.com/dopeCape/merger/internall/adapters/queue"
	"github.com/dopeCape/merger/internall/container"
	"github.com/dopeCape/merger/internall/pkg/db"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/dopeCape/merger/internall/ports/repository"
	"github.com/spf13/viper"
)

// InitFunction type to explicitly define the function signature
type InitFunction func()

func main() {
	// TODO : fix this.
	viper.SetConfigFile("/home/baby/workflow/projects/merger/apps/core/.env")
	viper.ReadInConfig()
	viper.AutomaticEnv()
	err := db.InitDB(db.Config{
		Host:     viper.GetString("DB_HOST"),
		Port:     viper.GetString("DB_PORT"),
		User:     viper.GetString("DB_USER"),
		Password: viper.GetString("DB_PASSWORD"),
		DBName:   viper.GetString("DB_NAME"),
		SSLMode:  "disable",
	})
	if err != nil {
		panic(err)
	}

	// Build the dependency injection container
	c := container.BuildContainer()

	// Initialize the repositories and other dependencies first
	// This is important because InitTaskUpdateChannel needs them
	var repo repository.Repository
	var obs *observibility.Observibility

	if err := c.Invoke(func(r repository.Repository, o *observibility.Observibility) {
		repo = r
		obs = o
	}); err != nil {
		log.Fatalf("Failed to get repository and observability: %v", err)
		os.Exit(1)
	}

	// Manually initialize the task update channel
	queue.InitTaskUpdateChannel(repo, obs)
	fmt.Println("Task update channel initialized")

	// Start the task worker
	if err := c.Invoke(func(worker *queue.TaskWorker) {
		fmt.Println("Starting task worker...")

		// Start the worker (this will block until shutdown)
		if err := worker.Start(); err != nil {
			log.Fatalf("Worker error: %v", err)
			os.Exit(1)
		}
	}); err != nil {
		log.Fatalf("Failed to start worker: %v", err)
		os.Exit(1)
	}
}
