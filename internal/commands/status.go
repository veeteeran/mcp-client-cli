package commands

import (
	"fmt"

	"github.com/viet/mcp-client-cli/internal/manager"
)

func HandleStatus(m *manager.Manager) {
	projectStatuses := m.GetProjectStatus()
	responsive := 0
	unresponsive := 0
	stopped := 0

	for _, status := range projectStatuses {
		switch status.Status {
		case manager.StatusResponsive:
			fmt.Printf("✅ %s: responsive\n", status.ProjectName)
			responsive++
		case manager.StatusUnresponsive:
			fmt.Printf("❌ %s: unresponsive\n", status.ProjectName)
			if status.Error != nil {
				fmt.Printf("\terror: %s\n", status.Error.Error())
			}
			unresponsive++
		case manager.StatusStopped:
			fmt.Printf("⏹️  %s: stopped\n", status.ProjectName)
			stopped++
		}
		fmt.Println()
	}

	fmt.Printf("Summary: %d responsive, %d stopped, %d unresponsive\n",
		responsive, stopped, unresponsive)
}
