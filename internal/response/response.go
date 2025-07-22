package response

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/viet/mcp-client-cli/internal/manager"
)

type BaseResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

func (b BaseResponse) GetSuccess() bool { return b.Success }
func (b BaseResponse) GetError() string { return b.Error }

type StartResponse struct {
	BaseResponse
	Message string `json:"message,omitempty"`
}

type StopResponse struct {
	BaseResponse
	Message string `json:"message,omitempty"`
}

type StatusResponse struct {
	BaseResponse
	Projects []manager.ProjectStatus `json:"projects,omitempty"`
}

type HealthResponse struct {
	BaseResponse
	Results []manager.HealthResult `json:"results,omitempty"`
}

type ToolResponse struct {
	BaseResponse
	Result manager.ToolResult
}

type ListToolsResponse struct {
	BaseResponse
	Result manager.ListToolsResult
}

type OrchestrateResponse struct {
	BaseResponse
	Results []manager.ToolResult
}

// Interface for common behavior
type ResponseInterface interface {
	GetSuccess() bool
	GetError() string
}

// Union constraint with common interface
type DaemonResponse interface {
	ResponseInterface
	BaseResponse | StartResponse | StopResponse | StatusResponse | HealthResponse | ToolResponse | ListToolsResponse | OrchestrateResponse
}

func SendJSONResponse[T DaemonResponse](w http.ResponseWriter, response T, statusCode int) {
	if !response.GetSuccess() {
		log.Printf("Request failed: %s", response.GetError())
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}
