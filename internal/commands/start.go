package commands

import (
	"flag"
	"fmt"

	"github.com/viet/mcp-client-cli/internal/manager"
)

func HandleStartProject(manager *manager.Manager, args []string) error {
	startFlag := flag.NewFlagSet("start", flag.ContinueOnError)

	name := startFlag.String("name", "", "Name of project to start")

	parseFlagError := startFlag.Parse(args)
	if parseFlagError != nil {
		return parseFlagError
	}

	if *name == "" {
		return fmt.Errorf("name of the project flag is missing")
	}

	startProjectError := manager.StartProject(*name)
	if startProjectError != nil {
		return startProjectError
	}

	fmt.Printf("Project %s started", *name)
	return nil
}
