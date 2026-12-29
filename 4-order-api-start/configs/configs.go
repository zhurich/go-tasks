package configs

import (
	"errors"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DSN string
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("нет .env, беру переменнные окружения")
	}

	conf := &Config{DSN: os.Getenv("DSN")}
	if conf.DSN == "" {
		return nil, errors.New("заполните DSN")
	}
	return conf, nil
}
