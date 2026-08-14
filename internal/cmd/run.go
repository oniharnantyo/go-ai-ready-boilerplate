// Package cmd provides CLI command definitions for the application.
package cmd

import (
	"context"
	"fmt"
	"os"

	_ "github.com/oniharnantyo/go-ai-ready-boilerplate/docs" // Swagger documentation
	"github.com/urfave/cli/v3"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/bootstrap"
)

// Execute creates and runs the CLI with the bootstrap functions.
// It handles command creation and execution, returning any errors that occur.
func Execute() error {
	app := &cli.Command{
		Name:  "app",
		Usage: "AI-ready Go boilerplate service",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "config",
				Aliases: []string{"c"},
				Value:   "config.yaml",
				Usage:   "path to configuration YAML file",
				Sources: cli.EnvVars("CONFIG_FILE"),
			},
		},
		Commands: []*cli.Command{
			apiCmd(bootstrap.Server),
			migrateCmd(bootstrap.Migrate),
		},
		Action: func(ctx context.Context, c *cli.Command) error {
			return bootstrap.Server(ctx, c.String("config"))
		},
	}

	if err := app.Run(context.Background(), os.Args); err != nil {
		return fmt.Errorf("command execution failed: %w", err)
	}
	return nil
}
