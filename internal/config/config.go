package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

const (
	EnvDev  = "dev"
	EnvTest = "test"
	EnvProd = "prod"
)

const (
	LogLevelDebug = "debug"
	LogLevelInfo  = "info"
	LogLevelWarn  = "warn"
	LogLevelError = "error"
)

type Config struct {
	Env                string
	LogLevel           string
	MaxLinksPerRequest int
	AppPort            string
}

func mustLoad(key string) string {
	env := os.Getenv(key)

	if len(env) == 0 {
		panic("Missing Env variable: " + key)
	}

	return env
}

func NewConfig() *Config {
	env := os.Getenv("APP_ENV")
	if len(env) == 0 {
		env = EnvProd
	}

	if env == EnvDev {
		if err := godotenv.Load(); err != nil {
			log.Fatal("failed to parse env")
		}
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if len(logLevel) == 0 {
		env = LogLevelInfo
	}

	maxLinks, err := strconv.Atoi(mustLoad("MAX_LINKS_PER_REQUEST"))
	if err != nil {
		log.Fatal("failed to parse MAX_LINKS_PER_REQUEST")
	}

	return &Config{
		Env:                env,
		LogLevel:           logLevel,
		MaxLinksPerRequest: maxLinks,
		AppPort:            mustLoad("APP_PORT"),
	}
}
