package main

import (
	"fmt"
	"os"

	"broadband-gis/internal/utils"
)

func main() {
	os.Setenv("ENCRYPTION_KEY", "supersecretkey12345678901234567890")
	encrypted, _ := utils.Encrypt("zte")
	fmt.Println("Encrypted zte:", encrypted)
	decrypted, _ := utils.Decrypt(encrypted)
	fmt.Println("Decrypted zte:", decrypted)
}
