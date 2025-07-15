package daemon

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/viet/mcp-client-cli/internal/config"
	"github.com/viet/mcp-client-cli/internal/manager"
	"github.com/viet/mcp-client-cli/internal/response"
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

func validateForecastParams(req DaemonRequest) (manager.WeatherForecastParams, error) {
	latitude, ok := req.Parameters["latitude"].(float64)
	if !ok {
		return manager.WeatherForecastParams{}, fmt.Errorf("latitude missing or invalid type")
	}

	longitude, ok := req.Parameters["longitude"].(float64)
	if !ok {
		return manager.WeatherForecastParams{}, fmt.Errorf("longitude missing or invalid type")
	}

	forecastParamsError := validation.ValidateGetForecastParams(latitude, longitude)
	if forecastParamsError != nil {
		return manager.WeatherForecastParams{}, forecastParamsError
	}

	return manager.WeatherForecastParams{
		Latitude:  latitude,
		Longitude: longitude,
	}, nil
}

func validateRepoParams(req DaemonRequest) (manager.GitHubRepoParams, error) {
	repo, ok := req.Parameters["repo"].(string)
	if !ok {
		return manager.GitHubRepoParams{}, fmt.Errorf("repo missing or invalid type")
	}

	// Check for exactly one forward slash
	if strings.Count(repo, "/") != 1 {
		return manager.GitHubRepoParams{}, fmt.Errorf("repo must be in format 'owner/repo'")
	}

	// Check both parts are non-empty
	parts := strings.Split(repo, "/")
	if parts[0] == "" || parts[1] == "" {
		return manager.GitHubRepoParams{}, fmt.Errorf("repo must be in format 'owner/repo'")
	}

	// Check for whitespace (spaces/tabs)
	if strings.Contains(repo, " ") || strings.Contains(repo, "\t") {
		return manager.GitHubRepoParams{}, fmt.Errorf("repo cannot contain spaces")
	}

	return manager.GitHubRepoParams{
		Repo: repo,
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

func NewRepoInfoRequest(repo string) DaemonRequest {
	return DaemonRequest{
		Command: "tool",
		Name:    "github",
		Tool:    "get-repo-info",
		Parameters: map[string]interface{}{
			"repo": repo,
		},
	}
}

func NewRecentCommitsRequest(repo string) DaemonRequest {
	return DaemonRequest{
		Command: "tool",
		Name:    "github",
		Tool:    "get-recent-commits",
		Parameters: map[string]interface{}{
			"repo": repo,
		},
	}
}

func NewSearchCodeRequest(query, repo, language, path string, limit int) DaemonRequest {
	return DaemonRequest{
		Command: "tool",
		Name:    "github",
		Tool:    "search-code",
		Parameters: map[string]interface{}{
			"query":    query,
			"repo":     repo,
			"language": language,
			"path":     path,
			"limit":    limit,
		},
	}
}

func NewPRRequest(repo, state, sort, direction string, limit int) DaemonRequest {
	return DaemonRequest{
		Command: "tool",
		Name:    "github",
		Tool:    "get-pull-requests",
		Parameters: map[string]interface{}{
			"repo":      repo,
			"state":     state,
			"limit":     limit,
			"sort":      sort,
			"direction": direction,
		},
	}
}

func NewRepoIssuesRequest(repo, state, sort, direction string, limit int) DaemonRequest {
	return DaemonRequest{
		Command: "tool",
		Name:    "github",
		Tool:    "list-issues",
		Parameters: map[string]interface{}{
			"repo":      repo,
			"state":     state,
			"limit":     limit,
			"sort":      sort,
			"direction": direction,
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

func validateSearchCodeParams(req DaemonRequest) (manager.SearchCodeParams, error) {
	query, ok := req.Parameters["query"].(string)
	if !ok {
		return manager.SearchCodeParams{}, fmt.Errorf("query string missing or invalid type")
	}

	// Optional parameters - check if they exist, then validate type
	var repo string
	if repoValue, exists := req.Parameters["repo"]; exists {
		if repoStr, ok := repoValue.(string); ok {
			repo = repoStr
		} else {
			return manager.SearchCodeParams{}, fmt.Errorf("repo parameter invalid type")
		}
	}

	if repo != "" {
		if _, err := validateRepoParams(req); err != nil {
			return manager.SearchCodeParams{}, err
		}
	}

	var language string
	if langValue, exists := req.Parameters["language"]; exists {
		if langStr, ok := langValue.(string); ok {
			language = langStr
		} else {
			return manager.SearchCodeParams{}, fmt.Errorf("language parameter invalid type")
		}
	}

	var path string
	if pathValue, exists := req.Parameters["path"]; exists {
		if pathStr, ok := pathValue.(string); ok {
			path = pathStr
		} else {
			return manager.SearchCodeParams{}, fmt.Errorf("path parameter invalid type")
		}
	}

	var limit int
	if limitValue, exists := req.Parameters["limit"]; exists {
		if limitInt, ok := limitValue.(float64); ok { // JSON numbers come as float64
			limit = int(limitInt)
		} else {
			return manager.SearchCodeParams{}, fmt.Errorf("limit parameter invalid type")
		}
	}

	return manager.SearchCodeParams{
		Query:    query,
		Repo:     repo,
		Language: language,
		Path:     path,
		Limit:    limit,
	}, nil
}

func validatePullRequestParams(req DaemonRequest) (manager.GitHubPullRequestParams, error) {
	repo, ok := req.Parameters["repo"].(string)
	if !ok {
		return manager.GitHubPullRequestParams{}, fmt.Errorf("repo missing or invalid type")
	}

	// Check for exactly one forward slash
	if strings.Count(repo, "/") != 1 {
		return manager.GitHubPullRequestParams{}, fmt.Errorf("repo must be in format 'owner/repo'")
	}

	// Check both parts are non-empty
	parts := strings.Split(repo, "/")
	if parts[0] == "" || parts[1] == "" {
		return manager.GitHubPullRequestParams{}, fmt.Errorf("repo must be in format 'owner/repo'")
	}

	// Check for whitespace (spaces/tabs)
	if strings.Contains(repo, " ") || strings.Contains(repo, "\t") {
		return manager.GitHubPullRequestParams{}, fmt.Errorf("repo cannot contain spaces")
	}

	var state string
	if stateValue, exists := req.Parameters["state"]; exists {
		if stateStr, ok := stateValue.(string); ok {
			state = stateStr
		} else {
			return manager.GitHubPullRequestParams{}, fmt.Errorf("state parameter invalid type")
		}
	}

	var sort string
	if sortValue, exists := req.Parameters["sort"]; exists {
		if sortStr, ok := sortValue.(string); ok {
			sort = sortStr
		} else {
			return manager.GitHubPullRequestParams{}, fmt.Errorf("sort parameter invalid type")
		}
	}

	var direction string
	if directionValue, exists := req.Parameters["direction"]; exists {
		if directionStr, ok := directionValue.(string); ok {
			direction = directionStr
		} else {
			return manager.GitHubPullRequestParams{}, fmt.Errorf("direction parameter invalid type")
		}
	}

	var limit int
	if limitValue, exists := req.Parameters["limit"]; exists {
		if limitInt, ok := limitValue.(float64); ok { // JSON numbers come as float64
			limit = int(limitInt)
		} else {
			return manager.GitHubPullRequestParams{}, fmt.Errorf("limit parameter invalid type")
		}
	}

	return manager.GitHubPullRequestParams{
		Repo:      repo,
		State:     state,
		Sort:      sort,
		Direction: direction,
		Limit:     limit,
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

func (d *Daemon) handleWeatherToolCall(w http.ResponseWriter, req DaemonRequest) {
	serverName := req.Name

	switch req.Tool {
	case "get-forecast":
		params, forecastRequestError := validateForecastParams(req)
		if forecastRequestError != nil {
			d.sendToolError(w, forecastRequestError, http.StatusBadRequest)
			return
		}

		toolResult, toolCallError := d.manager.CallTool(serverName, req.Tool, params)
		if toolCallError != nil {
			d.sendToolError(w, toolCallError, http.StatusInternalServerError)
			return
		}

		d.sendToolSuccess(w, toolResult)
		return
	case "get-alerts":
		params, validateError := validateWeatherAlertParams(req)
		if validateError != nil {
			d.sendToolError(w, validateError, http.StatusBadRequest)
			return
		}

		toolResult, toolCallError := d.manager.CallTool(serverName, req.Tool, params)
		if toolCallError != nil {
			d.sendToolError(w, toolCallError, http.StatusInternalServerError)
			return
		}

		d.sendToolSuccess(w, toolResult)
		return
	default:
		d.sendToolError(w, fmt.Errorf("tool %s is not configured for weather server", req.Tool), http.StatusBadRequest)
	}
}

func (d *Daemon) handleGitHubToolCall(w http.ResponseWriter, req DaemonRequest) {
	serverName := req.Name

	switch req.Tool {
	case "get-pull-requests":
		params, pullRequestError := validatePullRequestParams(req)
		if pullRequestError != nil {
			d.sendToolError(w, pullRequestError, http.StatusBadRequest)
			return
		}

		toolResult, toolCallError := d.manager.CallTool(serverName, req.Tool, params)
		if toolCallError != nil {
			d.sendToolError(w, toolCallError, http.StatusInternalServerError)
			return
		}

		d.sendToolSuccess(w, toolResult)
		return
	case "get-repo-info":
		params, repoRequestError := validateRepoParams(req)
		if repoRequestError != nil {
			d.sendToolError(w, repoRequestError, http.StatusBadRequest)
			return
		}

		toolResult, toolCallError := d.manager.CallTool(serverName, req.Tool, params)
		if toolCallError != nil {
			d.sendToolError(w, toolCallError, http.StatusInternalServerError)
			return
		}

		d.sendToolSuccess(w, toolResult)
		return
	case "get-recent-commits":
		params, repoRequestError := validateRepoParams(req)
		if repoRequestError != nil {
			d.sendToolError(w, repoRequestError, http.StatusBadRequest)
			return
		}

		toolResult, toolCallError := d.manager.CallTool(serverName, req.Tool, params)
		if toolCallError != nil {
			d.sendToolError(w, toolCallError, http.StatusInternalServerError)
			return
		}

		d.sendToolSuccess(w, toolResult)
		return
	case "list-issues":
		params, pullRequestError := validatePullRequestParams(req)
		if pullRequestError != nil {
			d.sendToolError(w, pullRequestError, http.StatusBadRequest)
			return
		}

		toolResult, toolCallError := d.manager.CallTool(serverName, req.Tool, params)
		if toolCallError != nil {
			d.sendToolError(w, toolCallError, http.StatusInternalServerError)
			return
		}

		d.sendToolSuccess(w, toolResult)
		return
	case "search-code":
		params, searchCodeRequestError := validateSearchCodeParams(req)
		if searchCodeRequestError != nil {
			d.sendToolError(w, searchCodeRequestError, http.StatusBadRequest)
			return
		}

		toolResult, toolCallError := d.manager.CallTool(serverName, req.Tool, params)
		if toolCallError != nil {
			d.sendToolError(w, toolCallError, http.StatusInternalServerError)
			return
		}

		d.sendToolSuccess(w, toolResult)
		return
	default:
		d.sendToolError(w, fmt.Errorf("tool %s is not configured for github server", req.Tool), http.StatusBadRequest)
	}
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
	serverName := req.Name

	switch serverName {
	case "weather":
		d.handleWeatherToolCall(w, req)
		return
	case "github":
		d.handleGitHubToolCall(w, req)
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
