package main

import (
	"log"
	"os"

	"github.com/viet/mcp-client-cli/examples/03-dev-assistant/internal/cli"
	"github.com/viet/mcp-client-cli/examples/03-dev-assistant/internal/daemon"
	"github.com/viet/mcp-client-cli/internal/config"
	"github.com/viet/mcp-client-cli/internal/manager"
)

func main() {
	if len(os.Args) < 2 {
		log.Println("No command given to dev-assistant")
		return
	}
	command := os.Args[1]

	if command == "daemon" {
		if len(os.Args) < 3 {
			log.Println("No command given to daemon")
			log.Println("Usage: dev-assistant daemon <command>")
			return
		}

		fileData, fileError := config.LoadConfig("config.yaml")
		if fileError != nil {
			log.Fatalf("Failed to load config: %v", fileError)
		}

		logger := log.New(os.Stdout, "DEV_ASSISTANT: ", log.LstdFlags)
		manager := manager.NewManager(&fileData, config.SaveConfig, logger)

		daemon.StartDaemon(manager)
	} else {
		cli.HandleClient()
	}
}
