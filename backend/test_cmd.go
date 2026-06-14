package main

import (
	"broadbandgis/internal/models"
	"broadbandgis/internal/repositories"
	"broadbandgis/internal/ssh"
	"broadbandgis/internal/utils"
	"fmt"
	"log"
	"os"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	db, err := gorm.Open(sqlite.Open("data/broadband_gis.db"), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	var olt models.OLTDevice
	if err := db.First(&olt, 1).Error; err != nil {
		log.Fatal(err)
	}

	password, err := utils.Decrypt(olt.PasswordEncrypted)
	if err != nil {
		log.Fatal(err)
	}

	pool := ssh.NewSSHPool()
	client, err := pool.GetOrConnect(olt.ID, olt.IPAddress, olt.Port, olt.Username, password)
	if err != nil {
		log.Fatal(err)
	}

	command := os.Args[1]
	output, err := client.Execute(command)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("OUTPUT:")
	fmt.Println(output)
}
