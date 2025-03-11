package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Starting worker process")

	for {
		fmt.Println("Worker is processing...")
		time.Sleep(5 * time.Second)
	}
}
