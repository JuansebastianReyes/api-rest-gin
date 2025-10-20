package until

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func ChargeEnv() {
	// Cargar variables de entorno desde el archivo .env
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}
}

func GetEnv(key string) string {
	ChargeEnv()
	return os.Getenv(key)
}
