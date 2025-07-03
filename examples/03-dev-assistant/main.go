package main

import (
	"fmt"
	"log"
	"os"

	"github.com/viet/mcp-client-cli/internal/commands"
	"github.com/viet/mcp-client-cli/internal/config"
	"github.com/viet/mcp-client-cli/internal/manager"
)

func main() {
	fileData, fileError := config.LoadConfig("config.yaml")
	if fileError != nil {
		fmt.Println(fileError)
		return
	}

	logger := log.New(os.Stdout, "DEV_ASSISTANT: ", log.LstdFlags)
	manager := manager.NewManager(&fileData, config.SaveConfig, logger)

	if len(os.Args) < 2 {
		fmt.Println("No command given to dev-assistant")
		fmt.Println("Usage: dev-assistant <command> [flags]")
		return
	}
	command := os.Args[1]

	switch command {
	case "start":
		startProjectError := commands.HandleStartProject(manager, os.Args[2:])
		if startProjectError != nil {
			fmt.Println(startProjectError)
			return
		}
	case "stop":
		stopProjectError := commands.HandleStopProject(manager, os.Args[2:])
		if stopProjectError != nil {
			fmt.Println(stopProjectError)
			return
		}
	case "add":
		addProjectError := commands.HandleAddProject(manager, os.Args[2:])
		if addProjectError != nil {
			fmt.Println(addProjectError)
			return
		}
	case "health":
		healthCheckError := commands.HandleCheckHealth(manager, os.Args[2:])
		if healthCheckError != nil {
			fmt.Println(healthCheckError)
			return
		}
	case "status":
		commands.HandleStatus(manager)
	}
}
