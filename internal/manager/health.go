package manager

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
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

type MCPError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

type MCPResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *MCPError   `json:"error,omitempty"`
}

func checkPath(project config.Project) HealthResult {
	pathError := checkPathExists(project.Path)
	if pathError != nil {
		return HealthResult{ProjectName: project.Name, IsHealthy: false, Reason: pathError.Error(), Checked: []string{"path exists"}}
	}

	return HealthResult{ProjectName: project.Name, IsHealthy: true, Reason: "", Checked: []string{"path exists"}}
}

type MCPConnection struct {
	Cmd    *exec.Cmd
	Stdin  io.WriteCloser
	Stdout io.ReadCloser
}

func StartServer(project config.Project, logger *log.Logger) (MCPConnection, error) {
	parts := strings.Split(project.Command, " ")
	cmd := exec.Command(parts[0], parts[1:]...)

	cmd.Dir = project.Path

	stdin, stdinPipeError := cmd.StdinPipe()
	if stdinPipeError != nil {
		logger.Printf("Failed to create stdin pipe: %v\n", stdinPipeError)
		return MCPConnection{}, stdinPipeError
	}

	stdout, stdoutPipeError := cmd.StdoutPipe()
	if stdoutPipeError != nil {
		logger.Printf("Failed to create stdout pipe: %v\n", stdoutPipeError)
		return MCPConnection{}, stdoutPipeError
	}

	cmdStartError := cmd.Start()
	if cmdStartError != nil {
		logger.Printf("Failed to start command: %v\n", cmdStartError)
		return MCPConnection{}, cmdStartError
	}

	logger.Printf("Server process started with PID: %d\n", cmd.Process.Pid)

	return MCPConnection{cmd, stdin, stdout}, nil
}

func InitializeServer(connection MCPConnection, logger *log.Logger) error {
	// send an initialize request
	initializeRequest := `{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": {"protocolVersion": "2025-06-18", "capabilities": {"roots": {"listChanged": true}, "sampling": {}, "elicitation": {}}, "clientInfo": {"name": "MCP CLI Client", "title": "MCP CLI Client", "version": "1.0.0"}}}`
	logger.Printf("Sending initialize request: %s\n", initializeRequest)
	_, initializeRequestWriteError := connection.Stdin.Write([]byte(initializeRequest + "\n"))
	if initializeRequestWriteError != nil {
		logger.Printf("Failed to write initialize request: %v\n", initializeRequestWriteError)
		return initializeRequestWriteError

	}
	logger.Printf("Initialize request sent successfully\n")

	// Log what we're trying to read
	logger.Printf("Waiting for server response...\n")

	// parse server response for errors
	initializeReadBuffer := make([]byte, 1024)
	n, stdoutReadError := connection.Stdout.Read(initializeReadBuffer)
	if stdoutReadError != nil {
		logger.Printf("Failed to read response: %v (read %d bytes)\n", stdoutReadError, n)
		if n > 0 {
			logger.Printf("Partial response received: %s\n", string(initializeReadBuffer[:n]))
		}
		return stdoutReadError
	}
	logger.Printf("Received %d bytes: %s\n", n, string(initializeReadBuffer[:n]))

	var initializeResponse MCPResponse
	unmarshalError := json.Unmarshal(initializeReadBuffer[:n], &initializeResponse)
	if unmarshalError != nil {
		logger.Printf("Failed to parse server response: %v", unmarshalError)
		return unmarshalError
	}

	if initializeResponse.Error != nil {
		logger.Printf("Server returned error - Code: %d, Message: %s",
			initializeResponse.Error.Code, initializeResponse.Error.Message)

		// Include data if present
		if len(initializeResponse.Error.Data) > 0 {
			logger.Printf("Error data: %s", string(initializeResponse.Error.Data))
			return fmt.Errorf("MCP error %d: %s (data: %s)",
				initializeResponse.Error.Code,
				initializeResponse.Error.Message,
				string(initializeResponse.Error.Data))
		}

		return fmt.Errorf("MCP error %d: %s",
			initializeResponse.Error.Code,
			initializeResponse.Error.Message)
	}

	// send an initialized notification
	initializedNotificationRequest := `{"jsonrpc": "2.0", "method": "notifications/initialized"}`
	_, initializedNotificationRequestWriteError := connection.Stdin.Write([]byte(initializedNotificationRequest + "\n"))
	if initializedNotificationRequestWriteError != nil {
		logger.Printf("Failed to send initialized notification: %v", initializedNotificationRequestWriteError)
		return initializedNotificationRequestWriteError
	}

	// There is no response sent after the initialized notification request
	logger.Printf("MCP handshake completed successfully")
	return nil
}

func checkMCPHandshake(project config.Project, logger *log.Logger) HealthResult {
	logger.Printf("Starting MCP handshake for %s\n", project.Name)

	connection, startServerError := StartServer(project, logger)
	if startServerError != nil {
		return HealthResult{ProjectName: project.Name, IsHealthy: false, Reason: startServerError.Error(), Checked: []string{"path exists", "handshake"}}
	}
	// Clean up everything when function exits
	defer connection.Stdin.Close()
	defer connection.Stdout.Close()
	defer connection.Cmd.Process.Kill()

	initializeServerError := InitializeServer(connection, logger)
	if initializeServerError != nil {
		return HealthResult{ProjectName: project.Name, IsHealthy: false, Reason: initializeServerError.Error(), Checked: []string{"path exists", "handshake"}}
	}

	// There is no response sent after the initialized notification request
	return HealthResult{ProjectName: project.Name, IsHealthy: true, Reason: "", Checked: []string{"path exists", "handshake"}}
}

func checkMCPServerHealthWithTimeout(project config.Project, timeout time.Duration, logger *log.Logger) HealthResult {
	channel := make(chan HealthResult, 1)

	go func() {
		result := checkMCPHandshake(project, logger)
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

func CheckMCPServerHealth(projects []config.Project, timeout time.Duration, logger *log.Logger) []HealthResult {
	var healthResults []HealthResult
	for _, project := range projects {
		pathResult := checkPath(project)
		if !pathResult.IsHealthy {
			healthResults = append(healthResults, pathResult)
			continue
		}

		handshakeResult := checkMCPServerHealthWithTimeout(project, timeout, logger)

		healthResults = append(healthResults, handshakeResult)
	}

	return healthResults
}
