package configs

import (
	"log"
	"os"

	"errors"

	"github.com/joho/godotenv"
)

type Config struct {
	Email    string
	Password string
	Address  string
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("Нет .env, беру переменные окружения")
	}
	conf := &Config{
		Email:    os.Getenv("EMAIL"),
		Password: os.Getenv("PASSWORD"),
		Address:  os.Getenv("ADDRESS"),
	}
	if conf.Email == "" || conf.Password == "" || conf.Address == "" {
		return nil, errors.New("Заполните Email, Password и Address")
	}

	return conf, nil
}
