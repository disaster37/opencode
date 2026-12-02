// Command {{.AppName}} is the {{.AppName}} entrypoint.
package main

import (
	"fmt"
	"os"

	"github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"

	"{{.ModulePath}}/internal/config"
	"{{.ModulePath}}/internal/handler"
	"{{.ModulePath}}/internal/repository"
	"{{.ModulePath}}/internal/service"
)

// version is injected at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	cfg := config.Load()

	// Wire dependencies from the inside out: repository → service → handler.
	repo := repository.NewMemoryGreetingRepository()
	greetings := service.NewGreetingService(repo, cfg.GreetingPrefix)
	cliHandler := handler.NewCLI(greetings)

	app := &cli.App{
		Name:    "{{.AppName}}",
		Usage:   "{{.AppName}}",
		Version: version,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "name",
				Value: "world",
				Usage: "name to greet",
			},
		},
		Action: func(c *cli.Context) error {
			// Debug keeps CLI output clean; raise the level to see startup logs.
			logrus.WithField("version", version).Debug("{{.AppName}} starting")
			return cliHandler.Run(c)
		},
	}

	if err := app.Run(os.Args); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
