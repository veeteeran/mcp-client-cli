package tools

import "github.com/viet/mcp-client-cli/internal/request"

func NewToolRequestBase(serverName, toolName string) request.DaemonRequest {
	return request.DaemonRequest{
		Command:    "tool",
		Name:       serverName,
		Tool:       toolName,
		Parameters: make(map[string]interface{}),
	}
}
