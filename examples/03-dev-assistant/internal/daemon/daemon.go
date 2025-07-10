package daemon

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/viet/mcp-client-cli/examples/03-dev-assistant/internal/response"
	"github.com/viet/mcp-client-cli/internal/manager"
	"github.com/viet/mcp-client-cli/internal/validation"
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

func NewDaemon(m *manager.Manager) *Daemon {
	return &Daemon{
		manager: m,
	}
}

func (d *Daemon) handleStart(w http.ResponseWriter, req DaemonRequest) {
	if req.Name == "" {
		res := response.StartResponse{
			BaseResponse: response.BaseResponse{
				Success: false,
				Error:   "name of the project flag is missing",
			},
		}
		response.SendJSONResponse(w, res, http.StatusBadRequest)
		return
	}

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
	if req.Name == "" {
		res := response.StopResponse{
			BaseResponse: response.BaseResponse{
				Success: false,
				Error:   "name of the project flag is missing",
			},
		}
		response.SendJSONResponse(w, res, http.StatusBadRequest)
		return
	}

	err := d.manager.StopProject(req.Name)

	if err != nil {
		res := response.StopResponse{
			BaseResponse: response.BaseResponse{Success: false, Error: err.Error()},
		}
		response.SendJSONResponse(w, res, http.StatusInternalServerError)
		return
	}

	res := response.StopResponse{
		BaseResponse: response.BaseResponse{Success: true},
		Message:      fmt.Sprintf("Project %s stopped successfully", req.Name),
	}
	response.SendJSONResponse(w, res, http.StatusOK)
}

func (d Daemon) handleToolCall(w http.ResponseWriter, req DaemonRequest) {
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
	serverName := req.Name

	latitude, ok := req.Parameters["latitude"].(float64)
	if !ok {
		res := response.ToolResponse{
			BaseResponse: response.BaseResponse{
				Success: false,
				Error:   "latitude missing or invalid type",
			},
		}
		response.SendJSONResponse(w, res, http.StatusBadRequest)
		return
	}

	longitude, ok := req.Parameters["longitude"].(float64)
	if !ok {
		res := response.ToolResponse{
			BaseResponse: response.BaseResponse{
				Success: false,
				Error:   "longitude missing or invalid type",
			},
		}
		response.SendJSONResponse(w, res, http.StatusBadRequest)
		return
	}

	forecastParamsError := validation.ValidateGetForecastParams(latitude, longitude)
	if forecastParamsError != nil {
		res := response.ToolResponse{
			BaseResponse: response.BaseResponse{Success: false, Error: forecastParamsError.Error()},
		}

		response.SendJSONResponse(w, res, http.StatusBadRequest)
		return
	}

	params := manager.WeatherForecastParams{
		Latitude:  latitude,
		Longitude: longitude,
	}
	toolResult, toolCallError := d.manager.CallTool(serverName, req.Tool, params)
	if toolCallError != nil {
		res := response.ToolResponse{
			BaseResponse: response.BaseResponse{Success: false, Error: toolCallError.Error()},
		}

		response.SendJSONResponse(w, res, http.StatusInternalServerError)
		return
	}

	res := response.ToolResponse{
		BaseResponse: response.BaseResponse{Success: true},
		Result:       toolResult,
	}
	response.SendJSONResponse(w, res, http.StatusOK)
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

	switch req.Command {
	case "start":
		d.handleStart(w, req)
	case "stop":
		d.handleStop(w, req)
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

func StartDaemon(m *manager.Manager) {
	if os.Args[2] != "start" && os.Args[2] != "stop" {
		log.Fatalf("Daemon command %s not implemented", os.Args[2])
	}

	daemon := NewDaemon(m)
	http.HandleFunc("/", daemon.handleRequest)
	log.Printf("Starting daemon on port :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
