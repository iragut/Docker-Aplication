package config

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Db_host             string
	Db_port             string
	Db_user             string
	Db_password         string
	Db_name             string
	App_port            string
	Keycloak_url        string
	Keycloak_realm      string
	Keycloak_client_id  string
	Redis_host          string
	Redis_port          string
	Redis_password      string
	Rate_limit_requests int
	Rate_limit_window   int
	Upload_dir          string
	Max_upload_size     int64
	Allowed_extensions  []string
}

func Load() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using environment variables")
	}

	return &Config{
		Db_host:             Get_env("DB_HOST", "localhost"),
		Db_port:             Get_env("DB_PORT", "3306"),
		Db_user:             Get_env("DB_USER", "user"),
		Db_password:         Get_env("DB_PASSWORD", "password"),
		Db_name:             Get_env("DB_NAME", "travel_journal"),
		App_port:            Get_env("APP_PORT", "8000"),
		Keycloak_url:        Get_env("KEYCLOAK_URL", "http://localhost:8080"),
		Keycloak_realm:      Get_env("KEYCLOAK_REALM", "travel-journal"),
		Keycloak_client_id:  Get_env("KEYCLOAK_CLIENT_ID", "travel-app"),
		Redis_host:          Get_env("REDIS_HOST", "localhost"),
		Redis_port:          Get_env("REDIS_PORT", "6379"),
		Redis_password:      Get_env("REDIS_PASSWORD", ""),
		Rate_limit_requests: parse_int(Get_env("RATE_LIMIT_REQUESTS", "10")),
		Rate_limit_window:   parse_int(Get_env("RATE_LIMIT_WINDOW", "60")),
		Upload_dir:          Get_env("UPLOAD_DIR", "./uploads"),
		Max_upload_size:     parse_int64(Get_env("MAX_UPLOAD_SIZE", "10485760")),
		Allowed_extensions:  parse_extensions(Get_env("ALLOWED_EXTENSIONS", "jpg,jpeg,png,gif,webp")),
	}
}

func Get_env(key, default_value string) string {
	value := os.Getenv(key)
	if value == "" {
		return default_value
	}
	return value
}

func parse_int(s string) int {
	var result int
	fmt.Sscanf(s, "%d", &result)
	return result
}

func parse_int64(s string) int64 {
	var result int64
	fmt.Sscanf(s, "%d", &result)
	return result
}

func parse_extensions(s string) []string {
	if s == "" {
		return []string{}
	}
	parts := []string{}
	for _, ext := range strings.Split(s, ",") {
		parts = append(parts, strings.TrimSpace(ext))
	}
	return parts
}
