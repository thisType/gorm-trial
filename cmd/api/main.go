package main

import (
	"fmt"
	"gorm-trial/internal/config"
	"gorm-trial/internal/database"
	"gorm-trial/internal/server"
	"log"
)

func main() {
	fmt.Println("Gorm trial is amazing")

	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := database.ConnectToDatabase(cfg.DatabaseUrl)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	defer func() {
		sqlDB, err := db.DB()
		if err != nil {
			log.Fatalf("failed to get database connection: %v", err)
		}
		err = sqlDB.Close()
		if err != nil {
			log.Fatalf("failed to close database connection: %v", err)
		}

	}()

	err = database.RunMigrations(db)
	if err != nil {
		log.Fatalf("Migrations failed: %v", err)
	}

	engine := server.NewGinServer(db, cfg.Port)

	err = engine.Run(":" + cfg.Port)
	if err != nil {
		log.Fatalf("failed to start server: %v", err)
	}

}
