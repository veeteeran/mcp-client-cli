package commands

import (
	"flag"
	"fmt"

	"github.com/viet/mcp-client-cli/examples/02-cli-structure/internal/workspace"
)

func HandleAddProject(manager *workspace.Manager, args []string) error {
	addProjectFlag := flag.NewFlagSet("add", flag.ContinueOnError)

	name := addProjectFlag.String("name", "", "Name of the project")
	path := addProjectFlag.String("path", "", "Path to the project")
	projectType := addProjectFlag.String("type", "", "Type of project")

	parseFlagError := addProjectFlag.Parse(args)
	if parseFlagError != nil {
		return parseFlagError
	}

	if *name == "" {
		return fmt.Errorf("name of the project flag is missing")
	}

	if *path == "" {
		return fmt.Errorf("path to the project is missing")
	}

	if *projectType == "" {
		return fmt.Errorf("project type is is missing")
	}

	addProjectError := manager.AddProject(*name, *path, *projectType)

	if addProjectError != nil {
		return addProjectError
	}

	fmt.Printf("Project %s added to config", *name)
	return nil
}
