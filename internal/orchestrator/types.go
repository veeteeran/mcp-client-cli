package orchestrator

import "github.com/viet/mcp-client-cli/internal/manager"

type ParsedToolSpec struct {
	ServerName    string
	ToolName      string
	RawParameters string
}

type OrchestratorResults struct {
	ToolsResults []manager.ToolResult
	Errors       []error
}

type ValidatedOrchestratorSpec struct {
	ServerName string
	ToolName   string
	Parameters map[string]interface{}
}
