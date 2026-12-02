// Package config loads process configuration from the environment in one place.
package config

import "os"

const defaultGreetingPrefix = "Hello"

// Config is the application configuration.
type Config struct {
	GreetingPrefix string
}

// Load reads configuration from the environment, applying defaults.
func Load() Config {
	prefix := os.Getenv("APP_GREETING_PREFIX")
	if prefix == "" {
		prefix = defaultGreetingPrefix
	}
	return Config{GreetingPrefix: prefix}
}
