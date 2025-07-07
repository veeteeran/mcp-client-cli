package daemon

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/viet/mcp-client-cli/examples/03-dev-assistant/internal/response"
	"github.com/viet/mcp-client-cli/internal/manager"
)

type Daemon struct {
	manager *manager.Manager
}

type DaemonRequest struct {
	Command string `json:"command"`
	Name    string `json:"name,omitempty"`
	Path    string `json:"path,omitempty"`
	Type    string `json:"type,omitempty"`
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
		Message:      "Project started successfully",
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
	}
	// TODO add stop, status, health, add
}

func StartDaemon(m *manager.Manager) {
	if os.Args[2] != "start" {
		log.Fatalf("Daemon command %s not implemented", os.Args[2])
	}

	daemon := NewDaemon(m)
	http.HandleFunc("/", daemon.handleRequest)
	log.Printf("Starting daemon on port :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
