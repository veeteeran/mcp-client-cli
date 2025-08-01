package workspace

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/viet/mcp-client-cli/internal/config"
)

type HealthResult struct {
	ProjectName string
	IsHealthy   bool
	Reason      string
	Checked     []string
}

type response struct {
	Error  *json.RawMessage `json:"error"`
	Result interface{}      `json:"result"`
	ID     int              `json:"id"`
}

func checkPath(project config.Project) HealthResult {
	pathError := checkPathExists(project.Path)
	if pathError != nil {
		return HealthResult{ProjectName: project.Name, IsHealthy: false, Reason: pathError.Error(), Checked: []string{"path exists"}}
	}

	return HealthResult{ProjectName: project.Name, IsHealthy: true, Reason: "", Checked: []string{"path exists"}}
}

func checkMCPHandshake(project config.Project) HealthResult {
	parts := strings.Split(project.Command, " ")
	cmd := exec.Command(parts[0], parts[1:]...)

	stdin, stdinPipeError := cmd.StdinPipe()
	if stdinPipeError != nil {
		return HealthResult{ProjectName: project.Name, IsHealthy: false, Reason: stdinPipeError.Error(), Checked: []string{"path exists", "handshake"}}
	}
	defer stdin.Close() // Always close file

	stdout, stdoutPipeError := cmd.StdoutPipe()
	if stdoutPipeError != nil {
		return HealthResult{ProjectName: project.Name, IsHealthy: false, Reason: stdoutPipeError.Error(), Checked: []string{"path exists", "handshake"}}
	}
	defer stdout.Close()

	cmdStartError := cmd.Start()
	if cmdStartError != nil {
		return HealthResult{ProjectName: project.Name, IsHealthy: false, Reason: cmdStartError.Error(), Checked: []string{"path exists", "handshake"}}
	}
	defer cmd.Process.Kill() // Always stop the server

	// send an initialize request
	initializeRequest := `{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "initialize",
  "params": {
    "protocolVersion": "2025-06-18",
    "capabilities": {
      "roots": {
        "listChanged": true
      },
      "sampling": {},
      "elicitation": {}
    },
    "clientInfo": {
      "name": "MCP CLI Client",
      "title": "MCP CLI Client",
      "version": "1.0.0"
    }
  }
}`
	_, initializeRequestWriteError := stdin.Write([]byte(initializeRequest + "\n"))
	if initializeRequestWriteError != nil {
		return HealthResult{ProjectName: project.Name, IsHealthy: false, Reason: initializeRequestWriteError.Error(), Checked: []string{"path exists", "handshake"}}

	}

	// parse server response for errors
	initializeReadBuffer := make([]byte, 1024)
	n, stdoutReadError := stdout.Read(initializeReadBuffer)
	if stdoutReadError != nil {
		return HealthResult{ProjectName: project.Name, IsHealthy: false, Reason: stdoutReadError.Error(), Checked: []string{"path exists", "handshake"}}
	}

	var initializeResponse response
	unmarshalError := json.Unmarshal(initializeReadBuffer[:n], &initializeResponse)
	if unmarshalError != nil {
		return HealthResult{ProjectName: project.Name, IsHealthy: false, Reason: unmarshalError.Error(), Checked: []string{"path exists", "handshake"}}
	}

	if initializeResponse.Error != nil {
		errorString := string(*initializeResponse.Error)
		return HealthResult{ProjectName: project.Name, IsHealthy: false, Reason: errorString, Checked: []string{"path exists", "handshake"}}
	}

	// send an initialized notification
	initializedNotificationRequest := `{
  "jsonrpc": "2.0",
  "method": "notifications/initialized"
}`
	_, initializedNotificationRequestWriteError := stdin.Write([]byte(initializedNotificationRequest + "\n"))
	if initializedNotificationRequestWriteError != nil {
		return HealthResult{ProjectName: project.Name, IsHealthy: false, Reason: initializedNotificationRequestWriteError.Error(), Checked: []string{"path exists", "handshake"}}
	}

	// There is no response sent after the initialized notification request
	return HealthResult{ProjectName: project.Name, IsHealthy: true, Reason: "", Checked: []string{"path exists", "handshake"}}
}

func checkMCPServerHealthWithTimeout(project config.Project, timeout time.Duration) HealthResult {
	channel := make(chan HealthResult, 1)

	go func() {
		result := checkMCPHandshake(project)
		channel <- result
	}()

	select {
	case result := <-channel:
		// Success: got result before timeout
		return result

	case <-time.After(timeout):
		// Timeout: health check took too long
		return HealthResult{
			ProjectName: project.Name,
			IsHealthy:   false,
			Reason:      fmt.Sprintf("Health check timed out after %v", timeout),
			Checked:     []string{"path exists", "healthcheck"},
		}
	}
}

func CheckMCPServerHealth(projects []config.Project, timeout time.Duration) []HealthResult {
	var healthResults []HealthResult
	for _, project := range projects {
		pathResult := checkPath(project)
		if !pathResult.IsHealthy {
			healthResults = append(healthResults, pathResult)
			continue
		}

		handshakeResult := checkMCPServerHealthWithTimeout(project, timeout)

		healthResults = append(healthResults, handshakeResult)
	}

	return healthResults
}
