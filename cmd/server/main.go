package main

import (
	"log"

	"github.com/adarshjeetAmplio/lms_backendGO/internal/config"
	"github.com/adarshjeetAmplio/lms_backendGO/internal/models"
)

func main() {
	// database connection
	// start server

	if err := config.ConnectDB(); err != nil {
		log.Fatalf("error while connecting to db: %v", err)
	}
	if err := config.DB.AutoMigrate(
		&models.Loan{},
		&models.EMI{},
		&models.Payment{},
	); err != nil {
		log.Fatalf("error while migrating: %v", err)
	}
	newHttpServer()
}
