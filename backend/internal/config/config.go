// Package config lee la configuración desde variables de entorno o un archivo .env.
package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// DevJWTSecret solo se usa si no se define JWT_SECRET. No debe usarse en producción.
const DevJWTSecret = "payvue-dev-secret-change-me"

// Config agrupa todos los parámetros del servidor.
type Config struct {
	Port           string
	DatabasePath   string
	UploadDir      string
	Environment    string
	JWTSecret      string
	TokenTTL       time.Duration
	AllowedOrigins []string
}

// Load carga .env (si existe) y devuelve la configuración con valores por defecto.
func Load() Config {
	if err := godotenv.Load(); err == nil {
		log.Println("Loaded configuration from .env")
	}

	cfg := Config{
		Port:           getEnv("PORT", "8080"),
		DatabasePath:   getEnv("DATABASE_PATH", "./data/payvue.db"),
		UploadDir:      getEnv("UPLOAD_DIR", "./uploads"),
		Environment:    getEnv("ENVIRONMENT", "development"),
		JWTSecret:      getEnv("JWT_SECRET", DevJWTSecret),
		TokenTTL:       time.Duration(getEnvInt("TOKEN_TTL_HOURS", 24)) * time.Hour,
		AllowedOrigins: splitList(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")),
	}

	if cfg.JWTSecret == DevJWTSecret {
		log.Println("WARNING: JWT_SECRET no está definido; se usa un secreto de desarrollo.")
	}
	return cfg
}

func getEnv(key, defaultValue string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if n, err := strconv.Atoi(os.Getenv(key)); err == nil && n > 0 {
		return n
	}
	return defaultValue
}

func splitList(value string) []string {
	var out []string
	for _, part := range strings.Split(value, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}
