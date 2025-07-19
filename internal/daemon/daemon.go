package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/viet/mcp-client-cli/internal/config"
	"github.com/viet/mcp-client-cli/internal/manager"
	"github.com/viet/mcp-client-cli/internal/response"
	"github.com/viet/mcp-client-cli/internal/validation"
)

type Daemon struct {
	manager *manager.Manager
	server  *http.Server
}

type DaemonRequest struct {
	Command    string                 `json:"command"`
	Name       string                 `json:"name,omitempty"`
	Path       string                 `json:"path,omitempty"`
	Type       string                 `json:"type,omitempty"`
	Tool       string                 `json:"tool,omitempty"`
	Parameters map[string]interface{} `json:"params,omitempty"`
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

func validateRepoFormat(repo string) error {
	// Check for exactly one forward slash
	if strings.Count(repo, "/") != 1 {
		return fmt.Errorf("repo must be in format 'owner/repo'")
	}

	// Check both parts are non-empty
	parts := strings.Split(repo, "/")
	if parts[0] == "" || parts[1] == "" {
		return fmt.Errorf("repo must be in format 'owner/repo'")
	}

	// Check for whitespace (spaces/tabs)
	if strings.Contains(repo, " ") || strings.Contains(repo, "\t") {
		return fmt.Errorf("repo cannot contain spaces")
	}

	return nil
}

func validateRepoParams(req DaemonRequest) (manager.GitHubRepoParams, error) {
	repo, ok := req.Parameters["repo"].(string)
	if !ok {
		return manager.GitHubRepoParams{}, fmt.Errorf("repo missing or invalid type")
	}

	if err := validateRepoFormat(repo); err != nil {
		return manager.GitHubRepoParams{}, err
	}

	return manager.GitHubRepoParams{
		Repo: repo,
	}, nil
}

func newToolRequestBase(serverName, toolName string) DaemonRequest {
	return DaemonRequest{
		Command:    "tool",
		Name:       serverName,
		Tool:       toolName,
		Parameters: make(map[string]interface{}),
	}
}

func NewForecastRequest(latitude, longitude float64) DaemonRequest {
	req := newToolRequestBase("weather", "get-forecast")
	req.Parameters["latitude"] = latitude
	req.Parameters["longitude"] = longitude
	return req
}

func NewWeatherAlertRequest(state string) DaemonRequest {
	req := newToolRequestBase("weather", "get-alerts")
	req.Parameters["state"] = state
	return req
}

func NewRepoInfoRequest(repo string) DaemonRequest {
	req := newToolRequestBase("github", "get-repo-info")
	req.Parameters["repo"] = repo
	return req
}

func NewRecentCommitsRequest(repo string) DaemonRequest {
	req := newToolRequestBase("github", "get-recent-commits")
	req.Parameters["repo"] = repo
	return req
}

func NewSearchCodeRequest(query, repo, language, path string, limit int) DaemonRequest {
	req := newToolRequestBase("github", "search-code")
	req.Parameters["query"] = query
	req.Parameters["repo"] = repo
	req.Parameters["language"] = language
	req.Parameters["path"] = path
	req.Parameters["limit"] = limit
	return req
}

func NewPRRequest(repo, state, sort, direction string, limit int) DaemonRequest {
	req := newToolRequestBase("github", "get-pull-requests")
	req.Parameters["repo"] = repo
	req.Parameters["state"] = state
	req.Parameters["sort"] = sort
	req.Parameters["direction"] = direction
	req.Parameters["limit"] = limit
	return req
}

func NewRepoIssuesRequest(repo, state, sort, direction string, limit int) DaemonRequest {
	req := newToolRequestBase("github", "list-issues")
	req.Parameters["repo"] = repo
	req.Parameters["state"] = state
	req.Parameters["sort"] = sort
	req.Parameters["direction"] = direction
	req.Parameters["limit"] = limit
	return req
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
			if err := validateRepoFormat(repo); err != nil {
				return manager.SearchCodeParams{}, err
			}
		} else {
			return manager.SearchCodeParams{}, fmt.Errorf("repo parameter invalid type")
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

func validateGitHubListParams(req DaemonRequest) (map[string]interface{}, error) {
	repo, ok := req.Parameters["repo"].(string)
	if !ok {
		return nil, fmt.Errorf("repo missing or invalid type")
	}

	if err := validateRepoFormat(repo); err != nil {
		return nil, err
	}

	var state string
	if stateValue, exists := req.Parameters["state"]; exists {
		if stateStr, ok := stateValue.(string); ok {
			state = stateStr
		} else {
			return nil, fmt.Errorf("state parameter invalid type")
		}
	}

	var sort string
	if sortValue, exists := req.Parameters["sort"]; exists {
		if sortStr, ok := sortValue.(string); ok {
			sort = sortStr
		} else {
			return nil, fmt.Errorf("sort parameter invalid type")
		}
	}

	var direction string
	if directionValue, exists := req.Parameters["direction"]; exists {
		if directionStr, ok := directionValue.(string); ok {
			direction = directionStr
		} else {
			return nil, fmt.Errorf("direction parameter invalid type")
		}
	}

	var limit int
	if limitValue, exists := req.Parameters["limit"]; exists {
		if limitInt, ok := limitValue.(float64); ok { // JSON numbers come as float64
			limit = int(limitInt)
		} else {
			return nil, fmt.Errorf("limit parameter invalid type")
		}
	}

	return map[string]interface{}{
		"repo":      repo,
		"state":     state,
		"sort":      sort,
		"direction": direction,
		"limit":     limit,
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
	s := &http.Server{
		Addr:    ":8080",
		Handler: nil,
	}
	return &Daemon{
		manager: m,
		server:  s,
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
		params, pullRequestError := validateGitHubListParams(req)
		if pullRequestError != nil {
			d.sendToolError(w, pullRequestError, http.StatusBadRequest)
			return
		}

		prParams := manager.GitHubPullRequestParams{
			Repo:      params["repo"].(string),
			State:     params["state"].(string),
			Sort:      params["sort"].(string),
			Direction: params["direction"].(string),
			Limit:     params["limit"].(int),
		}
		toolResult, toolCallError := d.manager.CallTool(serverName, req.Tool, prParams)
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
		params, pullRequestError := validateGitHubListParams(req)
		if pullRequestError != nil {
			d.sendToolError(w, pullRequestError, http.StatusBadRequest)
			return
		}

		repoIssuesParams := manager.GitHubRepoIssuesParams{
			Repo:      params["repo"].(string),
			State:     params["state"].(string),
			Sort:      params["sort"].(string),
			Direction: params["direction"].(string),
			Limit:     params["limit"].(int),
		}

		toolResult, toolCallError := d.manager.CallTool(serverName, req.Tool, repoIssuesParams)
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
	return command != "status" && command != "health" && command != "daemon-stop"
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
	case "daemon-stop":
		res := response.BaseResponse{
			Success: true,
		}
		response.SendJSONResponse(w, res, http.StatusOK)

		// Small delay to let response send, then stop
		go func() {
			time.Sleep(100 * time.Millisecond)
			d.stopDaemon()
		}()
	case "list-tools":
		serverName := req.Name
		listToolResult, listToolsError := d.manager.ListTools(serverName)
		if listToolsError != nil {
			res := response.StartResponse{
				BaseResponse: response.BaseResponse{Success: false, Error: listToolsError.Error()},
			}
			response.SendJSONResponse(w, res, http.StatusInternalServerError)
			return
		}

		res := response.ListToolsResponse{
			BaseResponse: response.BaseResponse{Success: true},
			Result:       listToolResult,
		}
		response.SendJSONResponse(w, res, http.StatusOK)
		return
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
	daemon.server.Handler = http.HandlerFunc(daemon.handleRequest)

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-signalChan
		fmt.Println("\nReceived interrupt signal, shutting down gracefully...")
		daemon.stopDaemon()
	}()

	log.Printf("Starting daemon on port :8080...")
	log.Fatal(daemon.server.ListenAndServe())
}

func (d *Daemon) stopDaemon() {
	d.manager.StopRunningProjects()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	d.server.Shutdown(ctx)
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
	case "stop":
		jsonData, _ := json.Marshal(DaemonRequest{Command: "daemon-stop"})
		jsonBody := bytes.NewReader(jsonData)
		resp, err := http.Post("http://localhost:8080", "application/json", jsonBody)
		if err != nil {
			return fmt.Errorf("failed to send stop request: %w", err)
		}
		defer resp.Body.Close()

		var daemonStopResponse response.BaseResponse
		if err := json.NewDecoder(resp.Body).Decode(&daemonStopResponse); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}

		if daemonStopResponse.Success {
			fmt.Println("✅ daemon stopped")
		} else {
			return fmt.Errorf("❌ Error stopping daemon: %s", daemonStopResponse.Error)
		}
		return nil
	default:
		fmt.Printf("daemon command %s not implemented\n", command)
	}

	return nil
}
