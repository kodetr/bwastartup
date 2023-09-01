package helper

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func JWTSecretKey() string {

	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalf("Some error occured. Err: %s", err)
	}

	val := os.Getenv("SECRET_KEY")

	return val
}
