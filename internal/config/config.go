package config

import (
	"fmt"
	"os"
)

// DB holds PostgreSQL connection parameters.
type DB struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

// DSN returns a PostgreSQL connection string.
func (d DB) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		d.Host, d.Port, d.User, d.Password, d.Name,
	)
}

// Load reads required environment variables. It aborts the process on any missing variable.
func LoadDB() DB {
	return DB{
		Host:     mustEnv("DB_HOST"),
		Port:     mustEnv("DB_PORT"),
		User:     mustEnv("DB_USER"),
		Password: mustEnv("DB_PASSWORD"),
		Name:     mustEnv("DB_NAME"),
	}
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic("required environment variable " + key + " is not set")
	}
	return v
}
