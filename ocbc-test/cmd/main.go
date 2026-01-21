package main

import (
	"log"
	"ocbc/internal/app/container"
	"ocbc/internal/app/router"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	c := container.NewDataContainer()
	r := router.SetupRouter(c)
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
