package commands

import (
	"flag"
	"fmt"

	"github.com/viet/mcp-client-cli/examples/02-cli-structure/internal/workspace"
)

func HandleStopProject(manager *workspace.Manager, args []string) error {
	stopFlag := flag.NewFlagSet("stop", flag.ContinueOnError)

	name := stopFlag.String("name", "", "Name of project to stop")

	parseFlagError := stopFlag.Parse(args)
	if parseFlagError != nil {
		return parseFlagError
	}

	if *name == "" {
		return fmt.Errorf("name of the project flag is missing")
	}

	stopProjectError := manager.StopProject(*name)
	if stopProjectError != nil {
		return stopProjectError
	}

	fmt.Printf("Project %s stopped", *name)
	return nil
}
