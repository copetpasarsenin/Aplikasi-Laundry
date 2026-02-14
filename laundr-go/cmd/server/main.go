package main

import (
	"fmt"
	"log"

	"laundr-go/internal/config"
	"laundr-go/internal/database"
	"laundr-go/internal/router"
)

func main() {
	// 1. Load configuration
	config.LoadConfig()
	log.Println("✅ Configuration loaded")

	// 2. Connect to database
	database.ConnectDatabase()
	log.Println("✅ Database ready")

	// 3. Setup router
	r := router.SetupRouter()
	log.Println("✅ Router configured")

	// 4. Start server
	port := config.AppConfig.AppPort
	log.Printf("🚀 Laundr App running on http://localhost:%s\n", port)

	if err := r.Run(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatal("❌ Failed to start server:", err)
	}
}
