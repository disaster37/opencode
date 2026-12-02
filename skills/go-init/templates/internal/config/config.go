// Package config loads process configuration from the environment in one place.
package config

import "os"

const (
	defaultGreetingPrefix = "Hello"
	defaultAddr           = "{{.ServicePort}}"
)

// Config is the application configuration.
type Config struct {
	GreetingPrefix string
	// Addr is the TCP address the HTTP server listens on (host:port).
	Addr string
}

// Load reads configuration from the environment, applying defaults.
func Load() Config {
	prefix := os.Getenv("APP_GREETING_PREFIX")
	if prefix == "" {
		prefix = defaultGreetingPrefix
	}
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = defaultAddr
	}
	return Config{GreetingPrefix: prefix, Addr: addr}
}
