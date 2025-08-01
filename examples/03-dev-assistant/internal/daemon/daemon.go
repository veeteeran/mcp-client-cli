package daemon

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/viet/mcp-client-cli/examples/03-dev-assistant/internal/response"
	"github.com/viet/mcp-client-cli/internal/config"
	"github.com/viet/mcp-client-cli/internal/manager"
	"github.com/viet/mcp-client-cli/internal/tools/validation"
)

type Daemon struct {
	manager *manager.Manager
}

type DaemonRequest struct {
	Command    string                 `json:"command"`
	Name       string                 `json:"name,omitempty"`
	Path       string                 `json:"path,omitempty"`
	Type       string                 `json:"type,omitempty"`
	Tool       string                 `json:"tool,omitempty"`
	Parameters map[string]interface{} `json:"params,omitempty"`
}

func NewForecastRequest(latitude, longitude float64) DaemonRequest {
	return DaemonRequest{
		Command: "tool",
		Name:    "weather",
		Tool:    "get-forecast",
		Parameters: map[string]interface{}{
			"latitude":  latitude,
			"longitude": longitude,
		},
	}
}

func validateForecastParams(req DaemonRequest) (manager.WeatherForecastParams, error) {
	latitude, ok := req.Parameters["latitude"].(float64)
	if !ok {
		return manager.WeatherForecastParams{}, fmt.Errorf("latitude missing or invalid type")
	}

	longitude, ok := req.Parameters["longitude"].(float64)
	if !ok {
		return manager.WeatherForecastParams{}, fmt.Errorf("longitude missing or invalid type")
	}

	if latitude > 90 || latitude < -90 {
		return manager.WeatherForecastParams{}, fmt.Errorf("latitude %f is not valid", latitude)
	}

	if longitude > 180 || longitude < -180 {
		return manager.WeatherForecastParams{}, fmt.Errorf("longitude %f is not valid", longitude)
	}

	return manager.WeatherForecastParams{
		Latitude:  latitude,
		Longitude: longitude,
	}, nil
}

func NewWeatherAlertRequest(state string) DaemonRequest {
	return DaemonRequest{
		Command: "tool",
		Name:    "weather",
		Tool:    "get-alerts",
		Parameters: map[string]interface{}{
			"state": state,
		},
	}
}

func validateWeatherAlertParams(req DaemonRequest) (manager.WeatherAlertParams, error) {
	state, ok := req.Parameters["state"].(string)
	if !ok {
		return manager.WeatherAlertParams{}, fmt.Errorf("state missing or invalid type")
	}

	return manager.WeatherAlertParams{
		State: state,
	}, nil
}

func (d *Daemon) sendToolError(w http.ResponseWriter, err error, statusCode int) {
	res := response.ToolResponse{
		BaseResponse: response.BaseResponse{Success: false, Error: err.Error()},
	}
	response.SendJSONResponse(w, res, statusCode)
}

func (d *Daemon) sendToolSuccess(w http.ResponseWriter, result manager.ToolResult) {
	res := response.ToolResponse{
		BaseResponse: response.BaseResponse{Success: true},
		Result:       result,
	}
	response.SendJSONResponse(w, res, http.StatusOK)
}

func NewDaemon(m *manager.Manager) *Daemon {
	return &Daemon{
		manager: m,
	}
}

func (d *Daemon) handleStart(w http.ResponseWriter, req DaemonRequest) {
	err := d.manager.StartProject(req.Name)
	if err != nil {
		res := response.StartResponse{
			BaseResponse: response.BaseResponse{Success: false, Error: err.Error()},
		}
		response.SendJSONResponse(w, res, http.StatusInternalServerError)
		return
	}

	res := response.StartResponse{
		BaseResponse: response.BaseResponse{Success: true},
		Message:      fmt.Sprintf("Project %s started successfully", req.Name),
	}
	response.SendJSONResponse(w, res, http.StatusOK)
}

func (d *Daemon) handleStop(w http.ResponseWriter, req DaemonRequest) {
	d.manager.StopProject(req.Name)

	res := response.StopResponse{
		BaseResponse: response.BaseResponse{Success: true},
		Message:      fmt.Sprintf("Project %s stopped successfully", req.Name),
	}
	response.SendJSONResponse(w, res, http.StatusOK)
}

func (d *Daemon) handleProjectStatus(w http.ResponseWriter) {
	status := d.manager.GetProjectStatus()

	res := response.StatusResponse{
		BaseResponse: response.BaseResponse{Success: true},
		Projects:     status,
	}
	response.SendJSONResponse(w, res, http.StatusOK)
}

func (d *Daemon) handleHealthCheck(w http.ResponseWriter, req DaemonRequest) {
	timeoutStr, ok := req.Parameters["timeout"].(string)
	if !ok {
		res := response.HealthResponse{
			BaseResponse: response.BaseResponse{Success: false, Error: "timeout missing"},
		}
		response.SendJSONResponse(w, res, http.StatusBadRequest)
		return
	}

	timeout, err := time.ParseDuration(timeoutStr)
	if err != nil {
		res := response.HealthResponse{
			BaseResponse: response.BaseResponse{Success: false, Error: err.Error()},
		}
		response.SendJSONResponse(w, res, http.StatusInternalServerError)
		return
	}

	results := d.manager.CheckHealth(timeout)

	res := response.HealthResponse{
		BaseResponse: response.BaseResponse{Success: true},
		Results:      results,
	}
	response.SendJSONResponse(w, res, http.StatusOK)

}

func (d *Daemon) handleToolCall(w http.ResponseWriter, req DaemonRequest) {
	if req.Tool == "" {
		res := response.ToolResponse{
			BaseResponse: response.BaseResponse{
				Success: false,
				Error:   "name of the tool is missing",
			},
		}
		response.SendJSONResponse(w, res, http.StatusBadRequest)
		return
	}

	switch req.Tool {
	case "get-forecast":
		tool, findToolError := d.manager.FindTool(req.Name, req.Tool)
		if findToolError != nil {
			d.sendToolError(w, findToolError, http.StatusInternalServerError)
		}

		validatedParams, validateError := validation.ValidateWithSchema(req.Parameters, tool.InputSchema, req.Name, req.Tool)
		if validateError != nil {
			d.sendToolError(w, validateError, http.StatusBadRequest)
			return
		}

		toolResult, toolCallError := d.manager.CallTool(req.Name, req.Tool, validatedParams)
		if toolCallError != nil {
			d.sendToolError(w, toolCallError, http.StatusInternalServerError)
			return
		}

		d.sendToolSuccess(w, toolResult)
		return
	case "get-alerts":
		tool, findToolError := d.manager.FindTool(req.Name, req.Tool)
		if findToolError != nil {
			d.sendToolError(w, findToolError, http.StatusInternalServerError)
		}

		validatedParams, validateError := validation.ValidateWithSchema(req.Parameters, tool.InputSchema, req.Name, req.Tool)
		if validateError != nil {
			d.sendToolError(w, validateError, http.StatusBadRequest)
			return
		}

		toolResult, toolCallError := d.manager.CallTool(req.Name, req.Tool, validatedParams)
		if toolCallError != nil {
			d.sendToolError(w, toolCallError, http.StatusInternalServerError)
			return
		}

		d.sendToolSuccess(w, toolResult)
		return
	default:
		d.sendToolError(w, fmt.Errorf("tool %s is not configured", req.Tool), http.StatusBadRequest)
	}
}

func requiresName(command string) bool {
	return command != "status" && command != "health"
}

func (d *Daemon) handleRequest(w http.ResponseWriter, r *http.Request) {
	// Only accept POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req DaemonRequest
	if decodeError := json.NewDecoder(r.Body).Decode(&req); decodeError != nil {
		res := response.BaseResponse{
			Success: false,
			Error:   decodeError.Error(),
		}
		response.SendJSONResponse(w, res, http.StatusBadRequest)
		return
	}

	if req.Name == "" && requiresName(req.Command) {
		res := response.BaseResponse{
			Success: false,
			Error:   "name of the server is missing",
		}
		response.SendJSONResponse(w, res, http.StatusBadRequest)
		return
	}

	switch req.Command {
	case "start":
		d.handleStart(w, req)
	case "stop":
		d.handleStop(w, req)
	case "status":
		d.handleProjectStatus(w)
	case "health":
		d.handleHealthCheck(w, req)
	case "tool":
		d.handleToolCall(w, req)
	default:
		res := response.BaseResponse{
			Success: false,
			Error:   fmt.Sprintf("Command %s is not configured", req.Command),
		}
		response.SendJSONResponse(w, res, http.StatusBadRequest)
	}
}

func startDaemon(m *manager.Manager) {
	daemon := NewDaemon(m)
	http.HandleFunc("/", daemon.handleRequest)
	log.Printf("Starting daemon on port :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func HandleDaemon(configPath string) error {
	if len(os.Args) < 3 {
		fmt.Println("No command given to daemon")
		fmt.Println("Usage: dev-assistant daemon <command>")
		return nil
	}

	command := os.Args[2]

	switch command {
	case "start":
		fileData, fileError := config.LoadConfig(configPath)
		if fileError != nil {
			return fmt.Errorf("failed to load config: %v", fileError)
		}

		logger := log.New(os.Stdout, "DEV_ASSISTANT: ", log.LstdFlags)
		manager := manager.NewManager(&fileData, config.SaveConfig, logger)
		startDaemon(manager)
	default:
		fmt.Printf("daemon command %s not implemented\n", command)
	}

	return nil
}
