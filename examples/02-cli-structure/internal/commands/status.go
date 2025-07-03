package commands

import (
	"fmt"

	"github.com/viet/mcp-client-cli/examples/02-cli-structure/internal/workspace"
)

func HandleStatus(manager *workspace.Manager) {
	projectStatuses := manager.GetProjectStatus()
	responsive := 0
	unresponsive := 0
	stopped := 0

	for _, status := range projectStatuses {
		switch status.Status {
		case workspace.StatusResponsive:
			fmt.Printf("✅ %s: responsive\n", status.ProjectName)
			responsive++
		case workspace.StatusUnresponsive:
			fmt.Printf("❌ %s: unresponsive\n", status.ProjectName)
			if status.Error != nil {
				fmt.Printf("\terror: %s\n", status.Error.Error())
			}
			unresponsive++
		case workspace.StatusStopped:
			fmt.Printf("⏹️  %s: stopped\n", status.ProjectName)
			stopped++
		}
		fmt.Println()
	}

	fmt.Printf("Summary: %d responsive, %d stopped, %d unresponsive\n",
		responsive, stopped, unresponsive)
}
