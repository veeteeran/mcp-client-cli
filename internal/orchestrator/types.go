package orchestrator

import "github.com/viet/mcp-client-cli/internal/manager"

type OrchestratorResults struct {
	ToolsResults []manager.ToolResult
	Errors       []error
}
