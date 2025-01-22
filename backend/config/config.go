package config

import (
	"os"

	"github.com/joho/godotenv"
)

func LoadEnvVariables() error {
  return godotenv.Load("../.env")
}

func GetPostgresConnectionString() string {
	return os.Getenv("POSTGRES_URL")
}

func GetSecretKeyOfToken() string {
	return os.Getenv("SECRET_KEY")
}
