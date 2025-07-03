package commands

import (
	"flag"
	"fmt"
	"strings"
	"time"

	"github.com/viet/mcp-client-cli/internal/manager"
)

func HandleCheckHealth(manager *manager.Manager, args []string) error {
	checkHealthFlag := flag.NewFlagSet("health", flag.ContinueOnError)

	timeout := checkHealthFlag.Duration("timeout", 20*time.Second, "Optional timeout for server health check")

	parseFlagError := checkHealthFlag.Parse(args)
	if parseFlagError != nil {
		return parseFlagError
	}

	healthResults := manager.CheckHealth(*timeout)
	healthyCount := 0

	for _, result := range healthResults {
		if result.IsHealthy {
			fmt.Printf("✅ %s: healthy\n", result.ProjectName)
			healthyCount++
		} else {
			fmt.Printf("❌ %s: unhealthy\n", result.ProjectName)
			fmt.Printf("\treason: %s\n", result.Reason)
		}
		fmt.Printf("\tchecked: %s\n\n", strings.Join(result.Checked, ", "))
	}

	fmt.Printf("Summary: %d/%d projects healthy\n", healthyCount, len(healthResults))

	return nil
}
