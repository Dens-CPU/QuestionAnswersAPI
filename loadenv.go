package questionanswersapi

import "github.com/joho/godotenv"

func Load() error {
	err := godotenv.Load(".env")
	err = godotenv.Load("../.env")
	err = godotenv.Load("../../.env")
	return err
}
