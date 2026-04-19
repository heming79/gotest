package main

import (
	"log"

	"gotest-api/config"
	"gotest-api/database"
	"gotest-api/routes"
)

func main() {
	cfg := config.LoadConfig()

	log.Println("Connecting to database...")
	database.InitDB(cfg)
	defer database.DB.Close()

	log.Println("Setting up routes...")
	r := routes.SetupRouter(cfg)

	log.Printf("Server starting on port %s...", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
