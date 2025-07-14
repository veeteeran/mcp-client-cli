package manager

import (
	"encoding/json"
	"errors"
	"fmt"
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

	return nil
}

func (m *Manager) StopProject(name string) error {
	connection, exists := m.runningProjects[name]
	if !exists {
		return fmt.Errorf("project with name '%s' is not running", name)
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
	m.logger.Printf("Successfully stopped project %s", name)
	return nil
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

func (w GitHubRepoParams) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"repo": w.Repo,
	}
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

func (m *Manager) CallTool(serverName, toolName string, params ToolParameter) (ToolResult, error) {
	connection, exists := m.runningProjects[serverName]
	if !exists {
		return ToolResult{}, fmt.Errorf("server %s not running", serverName)
	}

	m.logger.Printf("server %s calling tool %s", serverName, toolName)

	mcpRequest := getMCPToolRequest(toolName, params)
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

	// Log what we're trying to read
	m.logger.Printf("Waiting for %s server response...\n", serverName)

	// parse server response for errors
	mcpToolReadBuffer := make([]byte, 8192)
	n, stdoutReadError := connection.Stdout.Read(mcpToolReadBuffer)
	if stdoutReadError != nil {
		m.logger.Printf("Failed to read response: %v (read %d bytes)\n", stdoutReadError, n)
		if n > 0 {
			m.logger.Printf("Partial response received: %s\n", string(mcpToolReadBuffer[:n]))
		}
		return ToolResult{}, stdoutReadError
	}
	m.logger.Printf("Received %d bytes: %s\n", n, string(mcpToolReadBuffer[:n]))

	var mcpToolResponse MCPToolResponse
	unmarshalError := json.Unmarshal(mcpToolReadBuffer[:n], &mcpToolResponse)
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
