package cmd

import (
	"context"

	"github.com/urfave/cli/v3"
)

// migrateCmd creates the database migration command.
func migrateCmd(runMigrateFunc func(ctx context.Context, cfgPath, dir, dbURL string) error) *cli.Command {
	return &cli.Command{
		Name:  "migrate",
		Usage: "Apply SQL migrations using golang-migrate",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "dir",
				Aliases: []string{"d"},
				Value:   "migrations",
				Usage:   "directory containing migration files",
				Sources: cli.EnvVars("MIGRATIONS_DIR"),
			},
			&cli.StringFlag{
				Name:    "database-url",
				Aliases: []string{"db"},
				Usage:   "PostgreSQL connection URL (overrides database config from config file)",
				Sources: cli.EnvVars("DATABASE_URL"),
			},
		},
		Action: func(ctx context.Context, c *cli.Command) error {
			return runMigrateFunc(ctx, c.String("config"), c.String("dir"), c.String("database-url"))
		},
	}
}
