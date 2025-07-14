package main

import (
	"log"
	"os"

	"github.com/viet/mcp-client-cli/internal/cli"
	"github.com/viet/mcp-client-cli/internal/daemon"
)

func main() {
	if len(os.Args) < 2 {
		log.Println("No command given to dev-assistant")
		return
	}
	command := os.Args[1]

	if command == "daemon" {
		if daemonError := daemon.HandleDaemon("config.yaml"); daemonError != nil {
			log.Fatalf("Daemon failed: %v", daemonError.Error())
		}
	} else {
		cli.HandleClient()
	}
}
