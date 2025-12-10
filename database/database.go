package database

import (
	"fmt"
	"log"
	"os"

	"github.com/SteakBarbare/GobotLastWeb/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DBInstance struct {
	DB *gorm.DB
}

var DB DBInstance

func ConnectDb() {
	dsn := fmt.Sprintf("host=db user=postgres password=%s dbname=%s port=5432 sslmode=disable TimeZone=Europe/Paris",
		os.Getenv("postgres_password"), os.Getenv("postgres_db"))

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		fmt.Println(dsn)
		log.Fatal("Failed to connect to the database. \n", err)
		os.Exit(2)
	}

	log.Println("Connected to Database !")
	db.Logger = logger.Default.LogMode(logger.Info)

	log.Println("Running Migrations")
	db.AutoMigrate(&models.Message{})
	log.Println("Migrations complete !")

	DB = DBInstance{
		DB: db,
	}
}
