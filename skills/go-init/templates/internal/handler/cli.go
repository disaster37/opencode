// Package handler adapts the application to inbound interfaces. This file is
// the CLI adapter; add HTTP (Hertz) or gRPC adapters alongside it.
package handler

import (
	"fmt"

	"github.com/urfave/cli/v2"

	"{{.ModulePath}}/internal/service"
)

// CLI is the urfave/cli adapter for the greeting use case.
type CLI struct {
	greetings *service.GreetingService
}

// NewCLI wires the adapter to the application service.
func NewCLI(greetings *service.GreetingService) *CLI {
	return &CLI{greetings: greetings}
}

// Run handles the root command.
func (h *CLI) Run(c *cli.Context) error {
	greeting, err := h.greetings.Greet(c.Context, c.String("name"))
	if err != nil {
		return fmt.Errorf("greet: %w", err)
	}
	if _, err := fmt.Fprintln(c.App.Writer, greeting.Message); err != nil {
		return fmt.Errorf("write greeting: %w", err)
	}
	return nil
}
