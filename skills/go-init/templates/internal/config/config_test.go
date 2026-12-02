package config_test

import (
	"testing"

	"{{.ModulePath}}/internal/config"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want string
	}{
		{name: "defaults to Hello", env: "", want: "Hello"},
		{name: "reads the environment", env: "Hi", want: "Hi"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("APP_GREETING_PREFIX", tt.env)

			if got := config.Load().GreetingPrefix; got != tt.want {
				t.Errorf("GreetingPrefix = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoadAddr(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want string
	}{
		{name: "defaults to :8080", env: "", want: ":8080"},
		{name: "reads the environment", env: "127.0.0.1:9090", want: "127.0.0.1:9090"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("APP_ADDR", tt.env)

			if got := config.Load().Addr; got != tt.want {
				t.Errorf("Addr = %q, want %q", got, tt.want)
			}
		})
	}
}
