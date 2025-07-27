package manager

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/viet/mcp-client-cli/internal/config"
)

type ProjectStatusType string

const (
	StatusResponsive   ProjectStatusType = "responsive"
	StatusUnresponsive ProjectStatusType = "unresponsive"
	StatusStopped      ProjectStatusType = "stopped"
)

type ProjectStatus struct {
	ProjectName string
	IsRunning   bool
	Status      ProjectStatusType
	Error       error
}

func findProject(name string, projects []config.Project) (config.Project, error) {
	for _, project := range projects {
		if name == project.Name {
			return project, nil
		}
	}

	return config.Project{Name: name, Path: "", Type: "", Command: "", Mode: "", Description: ""}, fmt.Errorf("project with name '%s' does not exist", name)
}

func (m *Manager) StartProject(name string) error {
	m.logger.Printf("Starting project %s", name)
	// Check if project already running
	if _, exists := m.runningProjects[name]; exists {
		return fmt.Errorf("project with name '%s' is already running", name)
	}

	projects := m.GetProjects()
	project, findProjectError := findProject(name, projects)
	if findProjectError != nil {
		return findProjectError
	}

	connection, startServerError := StartServer(project, m.logger)
	if startServerError != nil {
		return startServerError
	}

	initializeServerError := InitializeServer(connection, m.logger)
	if initializeServerError != nil {
		return initializeServerError
	}

	m.runningProjects[name] = &connection

	toolsResult, listToolsError := m.ListTools(name)
	if listToolsError != nil {
		return listToolsError
	}

	m.toolCache[name] = toolsResult.Tools
	m.logger.Printf("Cached %d tools for server %s", len(toolsResult.Tools), name)
	for _, tool := range toolsResult.Tools {
		m.logger.Printf("  - %s: %s", tool.Name, tool.Description)
	}

	return nil
}

func (m *Manager) StopProject(name string) {
	connection, exists := m.runningProjects[name]
	if !exists {
		m.logger.Printf("project with name '%s' is not running", name)
	}

	closeStdinError := connection.Stdin.Close()
	if closeStdinError != nil {
		m.logger.Printf("Info: stdin already closed for %s: %v", name, closeStdinError)
	}

	closeStdoutError := connection.Stdout.Close()
	if closeStdoutError != nil {
		m.logger.Printf("Info: stdout already closed for %s: %v", name, closeStdoutError)
	}

	time.Sleep(2 * time.Second)

	status := m.CheckProjectRunning(name)
	if status.IsRunning {
		m.logger.Println("Sending SIGTERM")

		sigTermError := connection.Cmd.Process.Signal(syscall.SIGTERM)
		if sigTermError != nil {
			m.logger.Printf("Info: process may already be dead for %s: %v", name, sigTermError)
		}

		time.Sleep(2 * time.Second)

		afterSigterm := m.CheckProjectRunning(name)

		if afterSigterm.IsRunning {
			m.logger.Println("Sending SIGKILL")

			processKillError := connection.Cmd.Process.Kill()
			if processKillError != nil {
				m.logger.Printf("Info: process may already be dead for %s: %v", name, processKillError)
			}
		}
	}

	// Wait for the process to be reaped to avoid zombies
	if connection.Cmd.Process != nil {
		m.logger.Println("Waiting for process to be reaped...")
		waitError := connection.Cmd.Wait()
		if waitError != nil {
			m.logger.Printf("Process wait error (this is usually normal): %v\n", waitError)
		}
		m.logger.Println("Process successfully reaped")
	}

	delete(m.runningProjects, name)
	delete(m.toolCache, name)
	m.logger.Printf("Successfully stopped project %s", name)
}

func (m *Manager) CheckProjectRunning(name string) ProjectStatus {
	connection, exists := m.runningProjects[name]
	if !exists {
		return ProjectStatus{ProjectName: name, IsRunning: false, Status: StatusStopped}
	}

	signalError := connection.Cmd.Process.Signal(syscall.Signal(0))
	if signalError != nil {
		return ProjectStatus{ProjectName: name, IsRunning: true, Status: StatusUnresponsive, Error: signalError}
	}

	return ProjectStatus{ProjectName: name, IsRunning: true, Status: StatusResponsive}
}

func (m *Manager) GetProjectStatus() []ProjectStatus {
	projects := m.GetProjects()
	var statuses []ProjectStatus
	for _, project := range projects {
		projectStatus := m.CheckProjectRunning(project.Name)
		statuses = append(statuses, projectStatus)
	}

	return statuses
}

type ToolParameter interface {
	ToMap() map[string]interface{}
}

type WeatherForecastParams struct {
	Latitude  float64
	Longitude float64
}

func (w WeatherForecastParams) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"latitude":  w.Latitude,
		"longitude": w.Longitude,
	}
}

type WeatherAlertParams struct {
	State string
}

func (w WeatherAlertParams) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"state": w.State,
	}
}

type GitHubRepoParams struct {
	Repo string
}

func (g GitHubRepoParams) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"repo": g.Repo,
	}
}

type SearchCodeParams struct {
	Query    string `json:"query"`
	Repo     string `json:"repo,omitempty"`
	Language string `json:"language,omitempty"`
	Path     string `json:"path,omitempty"`
	Limit    int    `json:"limit,omitempty"`
}

func (s SearchCodeParams) ToMap() map[string]interface{} {
	result := map[string]interface{}{
		"query": s.Query,
	}

	if s.Repo != "" {
		result["repo"] = s.Repo
	}
	if s.Language != "" {
		result["language"] = s.Language
	}
	if s.Path != "" {
		result["path"] = s.Path
	}
	if s.Limit != 0 {
		result["limit"] = s.Limit
	}

	return result
}

type GitHubPullRequestParams struct {
	Repo      string
	State     string `json:"state,omitempty"`
	Limit     int    `json:"limit,omitempty"`
	Sort      string `json:"sort,omitempty"`
	Direction string `json:"direction,omitempty"`
}

func (g GitHubPullRequestParams) ToMap() map[string]interface{} {
	result := map[string]interface{}{
		"repo": g.Repo,
	}

	if g.State != "" {
		result["state"] = g.State
	}
	if g.Limit != 0 {
		result["limit"] = g.Limit
	}
	if g.Sort != "" {
		result["sort"] = g.Sort
	}
	if g.Direction != "" {
		result["direction"] = g.Direction
	}

	return result
}

type GitHubRepoIssuesParams struct {
	Repo      string
	State     string `json:"state,omitempty"`
	Limit     int    `json:"limit,omitempty"`
	Sort      string `json:"sort,omitempty"`
	Direction string `json:"direction,omitempty"`
}

func (g GitHubRepoIssuesParams) ToMap() map[string]interface{} {
	result := map[string]interface{}{
		"repo": g.Repo,
	}

	if g.State != "" {
		result["state"] = g.State
	}
	if g.Limit != 0 {
		result["limit"] = g.Limit
	}
	if g.Sort != "" {
		result["sort"] = g.Sort
	}
	if g.Direction != "" {
		result["direction"] = g.Direction
	}

	return result
}

type MCPToolParams struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

type MCPToolRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	Id      int           `json:"id"`
	Method  string        `json:"method"`
	Params  MCPToolParams `json:"params"`
}

type Content struct {
	Type string
	Text string
}
type ToolResult struct {
	Content []Content
	IsError bool
}
type MCPToolResponse struct {
	JSONRPC string
	Id      int
	Result  ToolResult
}

func getMCPToolRequest(toolName string, params ToolParameter) MCPToolRequest {
	return MCPToolRequest{
		JSONRPC: "2.0",
		Method:  "tools/call",
		Params: MCPToolParams{
			Name:      toolName,
			Arguments: params.ToMap(),
		},
	}
}

func getMCPToolRequestNew(toolName string, params map[string]interface{}) MCPToolRequest {
	return MCPToolRequest{
		JSONRPC: "2.0",
		Method:  "tools/call",
		Params: MCPToolParams{
			Name:      toolName,
			Arguments: params,
		},
	}
}

type MCPListToolParams struct {
	Cursor string `json:"cursor"`
}

type MCPListToolRequest struct {
	JSONRPC string            `json:"jsonrpc"`
	Method  string            `json:"method"`
	Id      int               `json:"id"`
	Params  MCPListToolParams `json:"params"`
}

type ToolsInputSchema struct {
	Type       string
	Properties map[string]interface{}
	Required   []string
}
type Tools struct {
	Name        string
	Title       string
	Description string
	InputSchema ToolsInputSchema
}
type ListToolsResult struct {
	Tools      []Tools
	NextCursor string
}
type ListToolsResponse struct {
	JSONRPC string
	Id      int
	Result  ListToolsResult
}

type FlexibleMCPResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	Id      int             `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   json.RawMessage `json:"error,omitempty"`
}

func getToolListRequest() MCPListToolRequest {
	return MCPListToolRequest{
		JSONRPC: "2.0",
		Method:  "tools/list",
		Id:      1,
		Params:  MCPListToolParams{Cursor: "optional-cursor-value"},
	}
}

// Handles responses larger than any fixed buffer size
func readJSONResponse(reader io.Reader) ([]byte, error) {
	scanner := bufio.NewScanner(reader)

	buf := make([]byte, 0, 32*1024)
	scanner.Buffer(buf, 512*1024)

	if scanner.Scan() {
		return scanner.Bytes(), nil
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return nil, fmt.Errorf("no data received")
}

// func (m *Manager) CallTool(serverName, toolName string, params ToolParameter) (ToolResult, error) {
// 	connection, exists := m.runningProjects[serverName]
// 	if !exists {
// 		return ToolResult{}, fmt.Errorf("server %s not running", serverName)
// 	}

// 	m.logger.Printf("server %s calling tool %s", serverName, toolName)

// 	mcpRequest := getMCPToolRequest(toolName, params)
// 	requestBytes, marshalError := json.Marshal(mcpRequest)
// 	if marshalError != nil {
// 		return ToolResult{}, fmt.Errorf("failed to marshal tool request: %w", marshalError)
// 	}

// 	request := string(requestBytes)
// 	m.logger.Printf("Sending tool call request %s\n", request)

// 	_, mcpToolRequestError := connection.Stdin.Write([]byte(request + "\n"))
// 	if mcpToolRequestError != nil {
// 		m.logger.Printf("Failed to write mcpToolRequest: %v\n", mcpToolRequestError)
// 		return ToolResult{}, mcpToolRequestError
// 	}

// 	m.logger.Printf("MCP tool request sent successfully\n")
// 	m.logger.Printf("Waiting for %s server response...\n", serverName)

// 	responseBytes, readError := readJSONResponse(connection.Stdout)
// 	if readError != nil {
// 		m.logger.Printf("Failed to read response: %v\n", readError)
// 		return ToolResult{}, readError
// 	}

// 	m.logger.Printf("Received %d bytes: %s\n", len(responseBytes), string(responseBytes))

// 	var mcpToolResponse MCPToolResponse
// 	unmarshalError := json.Unmarshal(responseBytes, &mcpToolResponse)
// 	if unmarshalError != nil {
// 		m.logger.Printf("Failed to parse server response: %v", unmarshalError)
// 		return ToolResult{}, unmarshalError
// 	}

// 	if mcpToolResponse.Result.IsError {
// 		m.logger.Printf("Server returned MCP tool error")

// 		var mcpToolErrorResponse []string
// 		if len(mcpToolResponse.Result.Content) > 0 {
// 			for _, c := range mcpToolResponse.Result.Content {
// 				m.logger.Printf("Error : %s", c.Text)
// 				mcpToolErrorResponse = append(mcpToolErrorResponse, c.Text)
// 			}
// 		}

// 		return ToolResult{}, errors.New(strings.Join(mcpToolErrorResponse, " "))
// 	}

// 	return ToolResult{Content: mcpToolResponse.Result.Content, IsError: mcpToolResponse.Result.IsError}, nil
// }

func (m *Manager) CallTool(serverName, toolName string, params map[string]interface{}) (ToolResult, error) {
	connection, exists := m.runningProjects[serverName]
	if !exists {
		return ToolResult{}, fmt.Errorf("server %s not running", serverName)
	}

	m.logger.Printf("server %s calling tool %s", serverName, toolName)

	mcpRequest := getMCPToolRequestNew(toolName, params)
	requestBytes, marshalError := json.Marshal(mcpRequest)
	if marshalError != nil {
		return ToolResult{}, fmt.Errorf("failed to marshal tool request: %w", marshalError)
	}

	request := string(requestBytes)
	m.logger.Printf("Sending tool call request %s\n", request)

	_, mcpToolRequestError := connection.Stdin.Write([]byte(request + "\n"))
	if mcpToolRequestError != nil {
		m.logger.Printf("Failed to write mcpToolRequest: %v\n", mcpToolRequestError)
		return ToolResult{}, mcpToolRequestError
	}

	m.logger.Printf("MCP tool request sent successfully\n")
	m.logger.Printf("Waiting for %s server response...\n", serverName)

	responseBytes, readError := readJSONResponse(connection.Stdout)
	if readError != nil {
		m.logger.Printf("Failed to read response: %v\n", readError)
		return ToolResult{}, readError
	}

	m.logger.Printf("Received %d bytes: %s\n", len(responseBytes), string(responseBytes))

	var mcpToolResponse MCPToolResponse
	unmarshalError := json.Unmarshal(responseBytes, &mcpToolResponse)
	if unmarshalError != nil {
		m.logger.Printf("Failed to parse server response: %v", unmarshalError)
		return ToolResult{}, unmarshalError
	}

	if mcpToolResponse.Result.IsError {
		m.logger.Printf("Server returned MCP tool error")

		var mcpToolErrorResponse []string
		if len(mcpToolResponse.Result.Content) > 0 {
			for _, c := range mcpToolResponse.Result.Content {
				m.logger.Printf("Error : %s", c.Text)
				mcpToolErrorResponse = append(mcpToolErrorResponse, c.Text)
			}
		}

		return ToolResult{}, errors.New(strings.Join(mcpToolErrorResponse, " "))
	}

	return ToolResult{Content: mcpToolResponse.Result.Content, IsError: mcpToolResponse.Result.IsError}, nil
}

func (m *Manager) ListTools(serverName string) (ListToolsResult, error) {
	connection, exists := m.runningProjects[serverName]
	if !exists {
		return ListToolsResult{}, fmt.Errorf("server %s not running", serverName)
	}

	m.logger.Printf("listing tools for server %s", serverName)

	toolListRequest := getToolListRequest()

	requestBytes, marshalError := json.Marshal(toolListRequest)
	if marshalError != nil {
		return ListToolsResult{}, fmt.Errorf("failed to marshal tool request: %w", marshalError)
	}

	request := string(requestBytes)
	m.logger.Printf("Sending list tools request %s\n", request)

	_, listToolsRequestError := connection.Stdin.Write([]byte(request + "\n"))
	if listToolsRequestError != nil {
		m.logger.Printf("Failed to write listToolsRequest: %v\n", listToolsRequestError)
		return ListToolsResult{}, listToolsRequestError
	}

	m.logger.Printf("MCP list tools request sent successfully\n")
	m.logger.Printf("Waiting for %s server response...\n", serverName)

	responseBytes, readError := readJSONResponse(connection.Stdout)
	if readError != nil {
		m.logger.Printf("Failed to read response: %v\n", readError)
		return ListToolsResult{}, readError
	}

	m.logger.Printf("Received %d bytes: %s\n", len(responseBytes), string(responseBytes))

	var flexResponse FlexibleMCPResponse
	unmarshalError := json.Unmarshal(responseBytes, &flexResponse)
	if unmarshalError != nil {
		m.logger.Printf("Failed to parse server response: %v", unmarshalError)
		return ListToolsResult{}, unmarshalError
	}

	if flexResponse.Error != nil {
		// Log the raw error for debugging
		m.logger.Printf("Server returned error: %s", string(flexResponse.Error))
		return ListToolsResult{}, fmt.Errorf("server returned error: %s", string(flexResponse.Error))
	}

	var toolsResponse struct {
		Tools      []Tools `json:"tools"`
		NextCursor string  `json:"nextCursor,omitempty"`
	}

	if err := json.Unmarshal(flexResponse.Result, &toolsResponse); err != nil {
		m.logger.Printf("Failed to parse tools list result: %v", err)
		return ListToolsResult{}, fmt.Errorf("failed to parse tools list: %w", err)
	}

	result := ListToolsResult{
		Tools:      toolsResponse.Tools,
		NextCursor: toolsResponse.NextCursor,
	}

	m.logger.Printf("Successfully parsed %d tools", len(result.Tools))
	return result, nil
}

func (m *Manager) FindTool(serverName, toolName string) (Tools, error) {
	tools, exists := m.toolCache[serverName]
	if !exists {
		return Tools{}, fmt.Errorf("no tools cached for server %s", serverName)
	}
	for _, t := range tools {
		if t.Name == toolName {
			return t, nil
		}
	}

	return Tools{}, fmt.Errorf("tool %s not found", toolName)
}

func (m *Manager) GetToolParams(serverName, toolName string) ([]string, error) {

	tool, findToolError := m.FindTool(serverName, toolName)
	if findToolError != nil {
		return nil, findToolError
	}

	toolParameters := slices.Collect(maps.Keys(tool.InputSchema.Properties))

	return toolParameters, nil
}

func (m *Manager) GetToolParamType(serverName, toolName, paramName string) (string, error) {
	tool, findToolError := m.FindTool(serverName, toolName)
	if findToolError != nil {
		return "", findToolError
	}

	param, exists := tool.InputSchema.Properties[paramName]
	if !exists {
		return "", fmt.Errorf("parameter %s not found in tool %s", paramName, toolName)
	}

	paramMap, ok := param.(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid parameter schema for %s", paramName)
	}

	paramType, exists := paramMap["type"]
	if !exists {
		return "", fmt.Errorf("no type specified for parameter %s", paramName)
	}

	typeStr, ok := paramType.(string)
	if !ok {
		return "", fmt.Errorf("invalid type format for parameter %s", paramName)
	}

	return typeStr, nil
}

func (m *Manager) IsParameterRequired(serverName, toolName, paramName string) (bool, error) {
	tool, findToolError := m.FindTool(serverName, toolName)
	if findToolError != nil {
		return false, findToolError
	}

	if _, exists := tool.InputSchema.Properties[paramName]; !exists {
		return false, fmt.Errorf("parameter %s not found in tool %s", paramName, toolName)
	}

	return slices.Contains(tool.InputSchema.Required, paramName), nil
}

func (m *Manager) GetRequiredToolParameters(serverName, toolName string) ([]string, error) {
	tool, findToolError := m.FindTool(serverName, toolName)
	if findToolError != nil {
		return nil, findToolError
	}

	return tool.InputSchema.Required, nil
}
