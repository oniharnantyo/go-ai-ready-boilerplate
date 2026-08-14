package cmd

import (
	"context"

	"github.com/urfave/cli/v3"
)

// apiCmd creates the API server command.
func apiCmd(runServerFunc func(ctx context.Context, cfgPath string) error) *cli.Command {
	return &cli.Command{
		Name:    "api",
		Aliases: []string{"server", "start"},
		Usage:   "Start the HTTP API server",
		Action: func(ctx context.Context, c *cli.Command) error {
			return runServerFunc(ctx, c.String("config"))
		},
	}
}
