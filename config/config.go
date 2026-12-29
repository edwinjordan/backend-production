package config

import (
	"os"
	"sync"

	"github.com/joho/godotenv"
)

var envLoaded bool
var envOnce sync.Once

func GetEnv(key string) string {
	envOnce.Do(func() {
		if err := godotenv.Load(".env"); err != nil {
			// .env file not found is okay, env vars may be set elsewhere
			_ = err
		}
		envLoaded = true
	})

	return os.Getenv(key)
}
