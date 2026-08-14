// Package main is the entrypoint for the application.
package main

import (
	"os"

	_ "github.com/oniharnantyo/go-ai-ready-boilerplate/docs" // Swagger documentation

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/cmd"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/pkg/logger"
)

// @title			Tasks API
// @description	Example slice of the hexagonal Go boilerplate.
// @version		0.1.0
// @host			localhost:8080
// @BasePath		/
// @schemes		http https
func main() {
	if err := cmd.Execute(); err != nil {
		logger.New("error").Error("fatal", "error", err)
		os.Exit(1)
	}
}
