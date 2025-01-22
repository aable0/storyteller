package config

import (
	"os"

	"github.com/joho/godotenv"
)

func LoadEnvVariables() error {
  return godotenv.Load()
}

func GetPostgresConnectionString() string {
	return os.Getenv("POSTGRES_URL")
}

func GetSecretKeyOfToken() string {
	return os.Getenv("SECRET_KEY")
}

func GetProduciton() bool {
  if os.Getenv("PRODUCTION") == "false" {
    return false
  } else {
    return true
  }
}
