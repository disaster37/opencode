// Command {{.AppName}} is the {{.AppName}} entrypoint.
package main

import (
	"fmt"
	"os"

	"github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"
)

// version is injected at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	app := &cli.App{
		Name:    "{{.AppName}}",
		Usage:   "{{.AppName}}",
		Version: version,
		Action: func(c *cli.Context) error {
			logrus.WithField("version", version).Info("{{.AppName}} starting")
			return run(c)
		},
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// run holds the program logic so main stays thin and testable.
func run(_ *cli.Context) error {
	return nil
}
