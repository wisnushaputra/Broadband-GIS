package main

import (
	"broadband-gis/internal/models"
	"broadband-gis/internal/repositories"
	"fmt"
	"log"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	db, err := gorm.Open(sqlite.Open("data/broadband_gis.db"), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	repositories.DB = db

	repo := repositories.NewCustomerRepository()
	filter := repositories.CustomerFilter{PONID: "9"}
	customers, total, err := repo.FindAll(10, 0, filter)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Total customers for pon 9: %d\n", total)
	for _, c := range customers {
		fmt.Printf("ID: %d, Name: %s, Status: %s, PON ID: %d\n", c.ID, c.Name, c.Status, c.PONID)
	}
}
