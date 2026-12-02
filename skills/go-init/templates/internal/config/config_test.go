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
