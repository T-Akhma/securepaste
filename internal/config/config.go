package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port string
}

func LoadConfig() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Println("Config loaded. Server port:", port)

	return &Config{
		Port: port,
	}
}
