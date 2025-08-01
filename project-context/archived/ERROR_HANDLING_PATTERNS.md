# Error Handling Patterns: TypeScript vs Go vs Rust

## ⚠️ DOCUMENTATION STATUS

**REQUIRES REVIEW**: This document contains comprehensive error handling patterns and examples, including speculative Phase 1.5 tool execution patterns that need to be walked through and confirmed before implementation. Architecture decisions around error categorization, retry patterns, and CLI error display should be discussed and approved rather than assumed.

---

## What We Learned

1. **TypeScript discriminated unions work best with BOOLEAN discriminators**
2. **Tuple-based Result types don't narrow properly in TypeScript**
3. **Object properties with explicit discriminators are more reliable**
4. **Sometimes simple is better than trying to match other language idioms**
5. **Go's explicit error handling is perfect for MCP client reliability**
6. **Cross-language MCP compatibility requires careful error structure mapping**
7. **Go's error-first design handles uncertain states better than boolean returns**
8. **Process management and system integration require sophisticated error handling**
9. **Command layer error handling requires flag parsing isolation and validation**
10. **Error context preservation is more valuable than string conversion for debugging**
11. **Professional CLI formatting benefits from structured error data models**
12. **Go zero values simplify optional error fields in structs**
13. **Enum-like constants with custom types provide type safety for status values**
14. **HTTP server error handling requires proper status codes and structured responses**
15. **Distributed system error handling must preserve context across process boundaries**
16. **Generic union constraints provide compile-time type safety for response systems**
17. **Daemon process error handling involves long-running state management**
18. **Tool execution errors must be distinguished from connection and protocol errors**

## Comparison: Error Handling Across Languages

### Rust

Rust has first-class Result<T, E> enum support with pattern matching

```rust
// Rust syntax
fn get_repo_info(repo: &str) -> Result<RepoInfo, String> {
    match validate_repo(repo) {
        Err(e) => return Err(e),
        Ok(_) => {}
    }

    match make_github_request(&format!("/repos/{}", repo)) {
        Ok(data) => Ok(data),
        Err(e) => Err(format!("GitHub API error: {}", e))
    }
}

// Usage with pattern matching
match get_repo_info("owner/repo") {
    Ok(repo_data) => {
        println!("Name: {}", repo_data.name);
        // TypeScript equivalent: result.data.name
    },
    Err(error) => {
        eprintln!("Error: {}", error);
        // TypeScript equivalent: result.error
    }
}

// Or with if let
if let Err(error) = get_repo_info("owner/repo") {
    eprintln!("Failed: {}", error);
    return;
}
// Continue with success case
```

### Go

Go uses multiple return values with nil error convention

```go
// Go syntax
func getRepoInfo(repo string) (*RepoInfo, error) {
    _, err := validateRepo(repo)
    if err != nil {
        return nil, err
    }

    data, err := makeGitHubRequest(fmt.Sprintf("/repos/%s", repo))
    if err != nil {
        return nil, fmt.Errorf("GitHub API error: %w", err)
    }

    return data, nil
}

// Usage - the classic Go error checking pattern
repoData, err := getRepoInfo("owner/repo")
if err != nil {
    log.Printf("Error: %v", err)
    return err  // or handle however
}
// Use repoData here - guaranteed to be non-nil
fmt.Printf("Name: %s", repoData.Name)
```

### Go - Real Working Examples (From MCP CLI Project)

#### Basic Error Handling (From tip calculator)

```go
// Real function from calculator/financial.go
func TipAmount(bill float64, percentage float64) (float64, error) {
    if bill < 0 {
        return 0, fmt.Errorf("bill amount %.2f cannot be negative", bill)
    }
    if percentage < 0 {
        return 0, fmt.Errorf("percentage %.2f cannot be negative", percentage)
    }
    tipAmount := bill * percentage
    return tipAmount, nil
}

// Usage in main.go
tip, err := calculator.TipAmount(20, 0.25)
if err != nil {
    fmt.Println("Error:", err)
    return
}
fmt.Printf("The tip is $%.2f\n", tip)
```

**Pattern demonstrated**:

- Error case: `return 0, fmt.Errorf(...)` (zero value + formatted error)
- Success case: `return tipAmount, nil` (result + no error)
- Caller checks: `if err != nil` then handle error, else use result
- Input validation with meaningful error messages
- `fmt.Errorf()` for formatted error strings with context

#### Advanced Error Handling (From workspace manager - Example 2)

```go
// Process management with sophisticated error handling
func (m *Manager) StartProject(name string) error {
    // Duplicate check with clear error message
    _, exists := m.runningProjects[name]
    if exists {
        return fmt.Errorf("project with name '%s' is already running", name)
    }

    // Project lookup with descriptive error
    projects := m.GetProjects()
    project, findProjectError := findProject(name, projects)
    if findProjectError != nil {
        return findProjectError  // "project with name 'xyz' does not exist"
    }

    // Process creation with system-level error handling
    parts := strings.Split(project.Command, " ")
    cmd := exec.Command(parts[0], parts[1:]...)
    cmd.Dir = project.Path

    cmdStartError := cmd.Start()
    if cmdStartError != nil {
        return cmdStartError  // System error: command not found, permission denied, etc.
    }

    // State tracking only after confirmed success
    m.runningProjects[name] = cmd
    return nil
}

// Process termination with cleanup error handling
func (m *Manager) StopProject(name string) error {
    cmd, exists := m.runningProjects[name]
    if !exists {
        return fmt.Errorf("project with name '%s' is not running", name)
    }

    // Handle kill errors appropriately
    processKillError := cmd.Process.Kill()
    if processKillError != nil {
        return processKillError  // System error: process already dead, permission issues
    }

    // Clean up state only after successful kill
    delete(m.runningProjects, name)
    return nil
}

// Process verification with system-level checking
func (m *Manager) CheckProjectRunning(name string) error {
    cmd, exists := m.runningProjects[name]
    if !exists {
        return fmt.Errorf("project with name '%s' is not running", name)
    }

    // Actual process verification using OS signals
    signalError := cmd.Process.Signal(syscall.Signal(0))
    if signalError != nil {
        return signalError  // Return ambiguous state as error vs boolean guessing
    }

    return nil  // Confirmed running
}
```

**Advanced patterns demonstrated**:

- **Error-first design**: Return errors for uncertain states vs boolean guessing
- **Specific error messages**: Tell user exactly what's wrong and what state is expected
- **State management**: Only track successful operations, clean up after confirmed actions
- **System integration**: Handle OS-level errors (process signals, file system, permissions)
- **Resource cleanup**: Ensure cleanup even when operations fail
- **Error propagation**: When to wrap (`fmt.Errorf("context: %w", err)`) vs return directly

#### HTTP Daemon Error Handling (From Phase 1.4 Implementation)

```go
// HTTP server error handling with structured responses
func (d *Daemon) handleRequest(w http.ResponseWriter, r *http.Request) {
    // Method validation with proper HTTP status
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    // JSON parsing with structured error response
    var req DaemonRequest
    if decodeError := json.NewDecoder(r.Body).Decode(&req); decodeError != nil {
        res := response.BaseResponse{
            Success: false,
            Error:   decodeError.Error(),
        }
        response.SendJSONResponse(w, res, http.StatusBadRequest)
        return
    }

    // Command routing with error context preservation
    switch req.Command {
    case "start":
        d.handleStart(w, req)
    default:
        res := response.BaseResponse{
            Success: false,
            Error:   fmt.Sprintf("unknown command: %s", req.Command),
        }
        response.SendJSONResponse(w, res, http.StatusBadRequest)
    }
}

// Specific command handler with Manager integration
func (d *Daemon) handleStart(w http.ResponseWriter, req DaemonRequest) {
    // Input validation with user-friendly error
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

    // Manager operation with error propagation
    err := d.manager.StartProject(req.Name)
    if err != nil {
        res := response.StartResponse{
            BaseResponse: response.BaseResponse{Success: false, Error: err.Error()},
        }
        response.SendJSONResponse(w, res, http.StatusInternalServerError)
        return
    }

    // Success response
    res := response.StartResponse{
        BaseResponse: response.BaseResponse{Success: true},
        Message:      "Project started successfully",
    }
    response.SendJSONResponse(w, res, http.StatusOK)
}
```

**HTTP daemon error patterns demonstrated**:

- **HTTP status code mapping**: 400 for client errors, 500 for server errors
- **Structured JSON responses**: Consistent error format across all endpoints
- **Error context preservation**: Manager errors propagated through HTTP layer
- **Input validation**: Clear messages for missing required fields
- **Resource cleanup**: Proper HTTP response handling and JSON encoding

#### Type-Safe Response System (From Phase 1.4 Architecture)

```go
// Embedded struct pattern with method promotion
type BaseResponse struct {
    Success bool   `json:"success"`
    Error   string `json:"error,omitempty"`
}

func (b BaseResponse) GetSuccess() bool { return b.Success }
func (b BaseResponse) GetError() string { return b.Error }

// Specific response types with automatic method inheritance
type StartResponse struct {
    BaseResponse        // Embedded - gets methods automatically
    Message      string `json:"message,omitempty"`
}

type ToolResponse struct {
    BaseResponse
    Server string      `json:"server,omitempty"`
    Tool   string      `json:"tool,omitempty"`
    Data   interface{} `json:"data,omitempty"`
}

// Generic union constraint for compile-time type safety
type DaemonResponse interface {
    ResponseInterface                               // Must have common methods
    BaseResponse | StartResponse | StatusResponse | ToolResponse // Must be one of these types
}

// Type-safe helper function preventing runtime errors
func SendJSONResponse[T DaemonResponse](w http.ResponseWriter, response T, statusCode int) {
    // Can use both union constraint AND common methods
    if !response.GetSuccess() {
        log.Printf("Request failed: %s", response.GetError())
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)
    json.NewEncoder(w).Encode(response)
}
```

**Type-safe response patterns demonstrated**:

- **Method promotion through embedding**: BaseResponse methods available on all response types
- **Generic union constraints**: Compile-time prevention of wrong response types
- **Interface composition**: Common behavior across response types
- **Zero value safety**: Optional fields automatically omitted from JSON

#### Command Layer Error Handling (From Example 2 Command Implementation)

```go
// NewFlagSet pattern with error context preservation
func HandleAddProject(manager *workspace.Manager, args []string) error {
    addProjectFlag := flag.NewFlagSet("add-project", flag.ContinueOnError)

    name := addProjectFlag.String("name", "", "Name of the project")
    path := addProjectFlag.String("path", "", "Path to the project")
    projectType := addProjectFlag.String("projectType", "", "Type of project")

    // Parse errors captured and returned
    parseError := addProjectFlag.Parse(args)
    if parseError != nil {
        return parseError
    }

    // Validation with specific user-friendly messages
    if *name == "" {
        return fmt.Errorf("name of the project flag is missing")
    }

    // Delegate to Manager and propagate errors
    addProjectError := manager.AddProject(*name, *path, *projectType)
    if addProjectError != nil {
        return addProjectError
    }

    return nil
}

// Professional CLI formatting with error context
func HandleCheckHealth(manager *workspace.Manager, args []string) error {
    healthResults := manager.CheckHealth(*timeout)
    healthyCount := 0

    for _, result := range healthResults {
        if result.IsHealthy {
            fmt.Printf("✅ %s: healthy\n", result.ProjectName)
            healthyCount++
        } else {
            fmt.Printf("❌ %s: unhealthy\n", result.ProjectName)
            // Error context preserved and displayed
            if result.Error != nil {
                fmt.Printf("\terror: %s\n", result.Error.Error())
            }
        }
    }

    fmt.Printf("Summary: %d/%d projects healthy\n", healthyCount, len(healthResults))
    return nil
}
```

**Command layer error patterns demonstrated**:

- **Flag parsing isolation**: Individual FlagSets prevent global conflicts
- **Error context preservation**: Parse errors and validation errors returned with context
- **User-friendly validation**: Clear messages about missing required flags
- **Error delegation**: Command handlers delegate to Manager and propagate errors
- **Professional CLI output**: Status symbols with conditional error display

#### MCP Protocol Error Handling (From Phase 1.3 Helper Functions)

```go
// Structured MCP error handling with JSON-RPC 2.0 compliance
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

// Complete MCP handshake with comprehensive error handling
func InitializeServer(connection MCPConnection, logger *log.Logger) error {
    // Send initialize request
    initializeRequest := `{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": {...}}`
    _, writeError := connection.Stdin.Write([]byte(initializeRequest + "\n"))
    if writeError != nil {
        logger.Printf("Failed to write initialize request: %v\n", writeError)
        return writeError
    }

    // Read and parse response with error handling
    readBuffer := make([]byte, 1024)
    n, readError := connection.Stdout.Read(readBuffer)
    if readError != nil {
        logger.Printf("Failed to read response: %v (read %d bytes)\n", readError, n)
        if n > 0 {
            logger.Printf("Partial response received: %s\n", string(readBuffer[:n]))
        }
        return readError
    }

    // JSON parsing with structured error handling
    var response MCPResponse
    unmarshalError := json.Unmarshal(readBuffer[:n], &response)
    if unmarshalError != nil {
        logger.Printf("Failed to parse server response: %v", unmarshalError)
        return unmarshalError
    }

    // MCP protocol-level error handling
    if response.Error != nil {
        logger.Printf("Server returned error - Code: %d, Message: %s",
            response.Error.Code, response.Error.Message)

        // Include data if present
        if len(response.Error.Data) > 0 {
            logger.Printf("Error data: %s", string(response.Error.Data))
            return fmt.Errorf("MCP error %d: %s (data: %s)",
                response.Error.Code,
                response.Error.Message,
                string(response.Error.Data))
        }

        return fmt.Errorf("MCP error %d: %s",
            response.Error.Code,
            response.Error.Message)
    }

    // Send initialized notification
    initializedNotification := `{"jsonrpc": "2.0", "method": "notifications/initialized"}`
    _, notificationError := connection.Stdin.Write([]byte(initializedNotification + "\n"))
    if notificationError != nil {
        logger.Printf("Failed to send initialized notification: %v", notificationError)
        return notificationError
    }

    logger.Printf("MCP handshake completed successfully")
    return nil
}
```

**MCP protocol error patterns demonstrated**:

- **JSON-RPC 2.0 compliance**: Structured error handling with code, message, and optional data
- **Multi-layer error handling**: Transport errors vs protocol errors vs application errors
- **Error context logging**: Detailed logging for debugging MCP communication
- **Partial data handling**: Log partial responses even when complete reading fails
- **Protocol state management**: Clean handshake sequence with proper error propagation

#### Health Checking with Complex Error Scenarios (From health.go)

```go
// MCP protocol health checking with comprehensive error handling
func checkMCPHandshake(project config.Project, logger *log.Logger) HealthResult {
    logger.Printf("Starting MCP handshake for %s\n", project.Name)

    connection, startServerError := StartServer(project, logger)
    if startServerError != nil {
        return HealthResult{
            ProjectName: project.Name,
            IsHealthy: false,
            Reason: startServerError.Error(),
            Checked: []string{"path exists", "handshake"},
        }
    }

    // Clean up everything when function exits
    defer connection.Stdin.Close()
    defer connection.Stdout.Close()
    defer connection.Cmd.Process.Kill()

    initializeServerError := InitializeServer(connection, logger)
    if initializeServerError != nil {
        return HealthResult{
            ProjectName: project.Name,
            IsHealthy: false,
            Reason: initializeServerError.Error(),
            Checked: []string{"path exists", "handshake"},
        }
    }

    // Success case
    return HealthResult{
        ProjectName: project.Name,
        IsHealthy: true,
        Reason: "",
        Checked: []string{"path exists", "handshake"},
    }
}

// Timeout wrapper for health checking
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
```

**Complex error handling patterns demonstrated**:

- **Resource management**: `defer` cleanup for pipes and processes
- **Layer-specific errors**: System errors vs protocol errors vs application errors
- **Consistent error structure**: All failures return same HealthResult format
- **Error context preservation**: Include what was being attempted when failure occurred
- **Early returns**: Fail fast with specific error information
- **Timeout handling**: Graceful timeout with specific error messages
- **Concurrent error handling**: Channel-based timeout patterns

### ProjectStatus Error Handling Pattern

```go
// Error context preservation vs boolean returns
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
    Error       error  // Preserve actual error for debugging
}

// Status checking with error context preservation
func (m *Manager) CheckProjectRunning(name string) ProjectStatus {
    cmd, exists := m.runningProjects[name]
    if !exists {
        return ProjectStatus{
            ProjectName: name,
            IsRunning: false,
            Status: StatusStopped,
        }
    }

    // System-level signal check with error preservation
    signalError := cmd.Process.Signal(syscall.Signal(0))
    if signalError != nil {
        return ProjectStatus{
            ProjectName: name,
            IsRunning: true,  // Process exists but unresponsive
            Status: StatusUnresponsive,
            Error: signalError,  // Preserve original error context
        }
    }

    return ProjectStatus{
        ProjectName: name,
        IsRunning: true,
        Status: StatusResponsive,
    }
}

// Usage with error context
func displayProjectStatus(status ProjectStatus) {
    switch status.Status {
    case StatusResponsive:
        fmt.Printf("✅ %s: responsive\n", status.ProjectName)
    case StatusUnresponsive:
        fmt.Printf("❌ %s: unresponsive\n", status.ProjectName)
        if status.Error != nil {
            // Use preserved error context for debugging
            fmt.Printf("\terror: %s\n", status.Error.Error())
        }
    case StatusStopped:
        fmt.Printf("⏹️  %s: stopped\n", status.ProjectName)
    }
}
```

**ProjectStatus error patterns demonstrated**:

- **Error context preservation**: Store actual error vs string for debugging capability
- **Enum-like constants**: Type-safe status values with custom types
- **Go zero values**: Automatic nil initialization for Error field when not needed
- **Structured error information**: Status + error context for comprehensive debugging
- **Professional display**: Conditional error display based on status type

### TypeScript (What We Ended Up With)

TypeScript doesn't have built-in Result types or pattern matching, so we simulate with discriminated unions

```typescript
interface RepoInfo {
  name: string;
  language: string | null;
  description: string | null;
}

type Result<T, E = string> =
  | { success: true; data: T }
  | { success: false; error: E };

async function getRepoInfo(repo: string): Promise<Result<RepoInfo>> {
  const validationResult = validateRepo(repo);
  if (!validationResult.success) {
    return { success: false, error: validationResult.error };
  }

  const apiResult = await makeGitHubRequest<RepoInfo>(`/repos/${repo}`);
  if (!apiResult.success) {
    return { success: false, error: `GitHub API error: ${apiResult.error}` };
  }

  return { success: true, data: apiResult.data };
}

// Usage - explicit success checking
const result = await getRepoInfo("owner/repo");
if (!result.success) {
  console.error("Error:", result.error);
  return; // or throw, or handle however
}
// TypeScript knows result.data is RepoInfo here
console.log("Name:", result.data.name);
```

## Go MCP Client Error Handling Patterns

### Distributed System Error Handling (Phase 1.4 Success)

```go
// Daemon process error handling with persistent state
type Daemon struct {
    manager *manager.Manager
}

// Cross-process error handling via HTTP
func (d *Daemon) handleToolCall(w http.ResponseWriter, req ToolRequest) {
    // Connection validation across process boundaries
    connection, exists := d.manager.runningProjects[req.ServerName]
    if !exists {
        res := ToolResponse{
            BaseResponse: BaseResponse{
                Success: false,
                Error:   fmt.Sprintf("server %s not running", req.ServerName),
            },
            ErrorType: "connection",
        }
        SendJSONResponse(w, res, http.StatusBadRequest)
        return
    }

    // Tool execution through persistent connection
    toolResult, err := d.callMCPTool(connection, req.ToolName, req.Parameters)
    if err != nil {
        // Distinguish error types for client handling
        errorType := categorizeToolError(err)
        res := ToolResponse{
            BaseResponse: BaseResponse{
                Success: false,
                Error:   err.Error(),
            },
            ErrorType: errorType,
        }

        statusCode := http.StatusInternalServerError
        if errorType == "parameter" {
            statusCode = http.StatusBadRequest
        }

        SendJSONResponse(w, res, statusCode)
        return
    }

    // Success response with tool data
    res := ToolResponse{
        BaseResponse: BaseResponse{Success: true},
        Server:       req.ServerName,
        Tool:         req.ToolName,
        Data:         toolResult,
    }
    SendJSONResponse(w, res, http.StatusOK)
}

// Error categorization for different handling strategies
func categorizeToolError(err error) string {
    errStr := err.Error()
    switch {
    case strings.Contains(errStr, "connection"):
        return "connection"
    case strings.Contains(errStr, "invalid parameter"):
        return "parameter"
    case strings.Contains(errStr, "tool not found"):
        return "tool"
    default:
        return "mcp"
    }
}
```

**Distributed system error patterns demonstrated**:

- **Process boundary error handling**: Errors preserved across HTTP communication
- **State validation**: Check connection state before attempting operations
- **Error categorization**: Different error types for different handling strategies
- **HTTP status mapping**: Appropriate status codes based on error type
- **Context preservation**: Tool and server information included in error responses

### Multi-Server Orchestration Error Handling

```go
// Multi-server coordinator with partial failure handling
type MCPOrchestrator struct {
    clients map[string]*MCPClient
}

// Execute tools across multiple servers with failure isolation
func (o *MCPOrchestrator) ExecuteWorkflow(steps []WorkflowStep) (*WorkflowResult, error) {
    result := &WorkflowResult{
        Steps:    make([]StepResult, 0, len(steps)),
        Failures: make([]StepFailure, 0),
    }

    for i, step := range steps {
        client, exists := o.clients[step.ServerName]
        if !exists {
            failure := StepFailure{
                Step:  i,
                Error: fmt.Errorf("server %s not available", step.ServerName),
            }
            result.Failures = append(result.Failures, failure)

            // Decide whether to continue or abort
            if step.Critical {
                return nil, fmt.Errorf("critical step %d failed: %w", i, failure.Error)
            }
            continue
        }

        stepResult, err := client.ExecuteTool(step.ToolName, step.Arguments)
        if err != nil {
            failure := StepFailure{
                Step:  i,
                Error: fmt.Errorf("step %d (%s): %w", i, step.Description, err),
            }
            result.Failures = append(result.Failures, failure)

            if step.Critical {
                return nil, fmt.Errorf("critical step %d failed: %w", i, err)
            }
            continue
        }

        result.Steps = append(result.Steps, StepResult{
            Step:   i,
            Result: stepResult,
        })
    }

    return result, nil
}
```

### Cross-Language MCP Compatibility

```go
// Handle TypeScript MCP server responses in Go client
type TypeScriptResult struct {
    Success bool            `json:"success"`
    Data    json.RawMessage `json:"data,omitempty"`
    Error   string          `json:"error,omitempty"`
}

// Convert TypeScript Result format to Go error pattern
func (c *MCPClient) callTypeScriptServer(toolName string, args map[string]interface{}) (interface{}, error) {
    response, err := c.transport.SendRequest(toolName, args)
    if err != nil {
        return nil, fmt.Errorf("transport error: %w", err)
    }

    var tsResult TypeScriptResult
    if err := json.Unmarshal(response, &tsResult); err != nil {
        return nil, fmt.Errorf("failed to parse TypeScript server response: %w", err)
    }

    // Convert TypeScript Result<T, E> to Go (data, error) pattern
    if !tsResult.Success {
        return nil, fmt.Errorf("server error: %s", tsResult.Error)
    }

    return tsResult.Data, nil
}

// Handle Go MCP server responses (native Go error pattern)
func (c *MCPClient) callGoServer(toolName string, args map[string]interface{}) (interface{}, error) {
    // Go servers return (data, error) directly via MCP protocol
    response, err := c.transport.SendRequest(toolName, args)
    if err != nil {
        return nil, err // Error already in Go format
    }

    return response, nil
}
```

### CLI-Specific Error Handling with HTTP Daemon

```go
// CLI error handling for daemon communication
func handleWeatherForecast(args []string) {
    forecastFlag := flag.NewFlagSet("get-forecast", flag.ContinueOnError)
    location := forecastFlag.String("location", "", "Location for forecast")

    if err := forecastFlag.Parse(args); err != nil {
        fmt.Printf("❌ Error parsing flags: %v\n", err)
        return
    }

    if *location == "" {
        fmt.Println("❌ Error: --location flag is required")
        return
    }

    // Create tool request for daemon
    request := ToolRequest{
        Command:    "tool-call",
        Server:     "weather-server",
        Tool:       "get-forecast",
        Parameters: map[string]interface{}{"location": *location},
    }

    // HTTP communication with daemon
    response, err := sendToolRequest(request)
    if err != nil {
        fmt.Printf("❌ Connection Error: %v\n", err)
        fmt.Println("💡 Hint: Is the daemon running? Start with 'go run main.go daemon start'")
        return
    }

    // Handle different error types from daemon
    if !response.Success {
        switch response.ErrorType {
        case "connection":
            fmt.Printf("🔌 Connection Error: %s\n", response.Error)
            fmt.Println("💡 Hint: Start weather server with 'go run main.go start --name=weather-server'")
        case "tool":
            fmt.Printf("🔧 Tool Error: %s\n", response.Error)
            fmt.Println("💡 Available tools: get-forecast, get-alerts")
        case "parameter":
            fmt.Printf("⚙️  Parameter Error: %s\n", response.Error)
            fmt.Println("💡 Check your --location value")
        default:
            fmt.Printf("❌ Error: %s\n", response.Error)
        }
        return
    }

    // Success - format and display tool result
    fmt.Printf("✅ Weather Forecast for %s\n", *location)
    formatWeatherData(response.Data)
}

// HTTP request helper with proper error handling
func sendToolRequest(request ToolRequest) (*ToolResponse, error) {
    jsonData, err := json.Marshal(request)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal request: %w", err)
    }

    resp, err := http.Post("http://localhost:8080", "application/json", bytes.NewReader(jsonData))
    if err != nil {
        return nil, fmt.Errorf("failed to connect to daemon: %w", err)
    }
    defer resp.Body.Close()

    var toolResponse ToolResponse
    if err := json.NewDecoder(resp.Body).Decode(&toolResponse); err != nil {
        return nil, fmt.Errorf("failed to parse daemon response: %w", err)
    }

    return &toolResponse, nil
}
```

**CLI daemon error patterns demonstrated**:

- **Error type categorization**: Different user messages based on error type
- **Helpful suggestions**: Context-specific hints for error resolution
- **HTTP error handling**: Connection vs parsing vs application errors
- **Resource cleanup**: Proper HTTP response body closing
- **User-friendly output**: Status symbols and clear error categorization

### Error Recovery and Retry Patterns

```go
// Retry mechanism for transient MCP failures
func (c *MCPClient) ExecuteToolWithRetry(toolName string, args map[string]interface{}) (*ToolResult, error) {
    const maxRetries = 3
    const baseDelay = 100 * time.Millisecond

    var lastErr error
    for attempt := 0; attempt < maxRetries; attempt++ {
        result, err := c.ExecuteTool(toolName, args)
        if err == nil {
            return result, nil
        }

        lastErr = err

        // Check if error is retryable
        if !isRetryableError(err) {
            return nil, fmt.Errorf("non-retryable error: %w", err)
        }

        // Exponential backoff
        delay := time.Duration(attempt) * baseDelay
        time.Sleep(delay)
    }

    return nil, fmt.Errorf("failed after %d attempts: %w", maxRetries, lastErr)
}

func isRetryableError(err error) bool {
    // Connection timeouts, temporary network issues, etc.
    if strings.Contains(err.Error(), "timeout") ||
       strings.Contains(err.Error(), "connection reset") ||
       strings.Contains(err.Error(), "temporary failure") {
        return true
    }
    return false
}

// Circuit breaker pattern for MCP server health
type CircuitBreaker struct {
    failures    int
    lastFailure time.Time
    maxFailures int
    timeout     time.Duration
}

func (cb *CircuitBreaker) Call(fn func() error) error {
    // Check if circuit is open (too many recent failures)
    if cb.failures >= cb.maxFailures {
        if time.Since(cb.lastFailure) < cb.timeout {
            return fmt.Errorf("circuit breaker open: too many failures")
        }
        // Reset after timeout
        cb.failures = 0
    }

    err := fn()
    if err != nil {
        cb.failures++
        cb.lastFailure = time.Now()
        return err
    }

    // Reset on success
    cb.failures = 0
    return nil
}
```

### Tool Execution Error Handling (Phase 1.5 Planning)

## Phase 1.5 Planning - REVIEW STATUS

**⚠️ NOTE (July 2025)**: This section contains architectural suggestions that may not reflect actual implementation decisions. During Phase 1.5 cleanup work, simpler validation approaches were chosen over the complex error categorization system described below.

**Actual Phase 1.5 Implementation**: Used shared validation package with multi-layer validation (CLI + daemon) rather than comprehensive ToolError struct system.

```go
// Tool execution with comprehensive error categorization
type ToolError struct {
    Type        string `json:"type"`        // "connection", "validation", "execution", "timeout"
    Message     string `json:"message"`
    ServerName  string `json:"server_name"`
    ToolName    string `json:"tool_name"`
    Parameters  map[string]interface{} `json:"parameters,omitempty"`
    Suggestions []string `json:"suggestions,omitempty"`
}

func (e *ToolError) Error() string {
    return fmt.Sprintf("%s error in %s.%s: %s", e.Type, e.ServerName, e.ToolName, e.Message)
}

// Tool execution with detailed error context
func (m *Manager) CallTool(serverName, toolName string, parameters map[string]interface{}) (interface{}, error) {
    // Connection validation
    connection, exists := m.runningProjects[serverName]
    if !exists {
        return nil, &ToolError{
            Type:        "connection",
            Message:     fmt.Sprintf("server %s not running", serverName),
            ServerName:  serverName,
            ToolName:    toolName,
            Suggestions: []string{fmt.Sprintf("Start server: go run main.go start --name=%s", serverName)},
        }
    }

    // Parameter validation
    if err := validateToolParameters(serverName, toolName, parameters); err != nil {
        return nil, &ToolError{
            Type:       "validation",
            Message:    err.Error(),
            ServerName: serverName,
            ToolName:   toolName,
            Parameters: parameters,
            Suggestions: []string{"Check parameter names and types", "Use --help for tool documentation"},
        }
    }

    // MCP tool request with timeout
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    result, err := m.sendMCPToolRequest(ctx, connection, toolName, parameters)
    if err != nil {
        if ctx.Err() == context.DeadlineExceeded {
            return nil, &ToolError{
                Type:        "timeout",
                Message:     "tool execution timed out after 30 seconds",
                ServerName:  serverName,
                ToolName:    toolName,
                Suggestions: []string{"Check if server is responsive", "Try simpler parameters"},
            }
        }

        return nil, &ToolError{
            Type:       "execution",
            Message:    err.Error(),
            ServerName: serverName,
            ToolName:   toolName,
            Suggestions: []string{"Check server logs for details", "Verify tool is available"},
        }
    }

    return result, nil
}

// CLI display for tool errors
func displayToolError(err error) {
    if toolErr, ok := err.(*ToolError); ok {
        switch toolErr.Type {
        case "connection":
            fmt.Printf("🔌 Connection Error: %s\n", toolErr.Message)
        case "validation":
            fmt.Printf("⚙️  Parameter Error: %s\n", toolErr.Message)
            if len(toolErr.Parameters) > 0 {
                fmt.Println("   Provided parameters:")
                for k, v := range toolErr.Parameters {
                    fmt.Printf("     %s: %v\n", k, v)
                }
            }
        case "execution":
            fmt.Printf("🔧 Tool Error: %s\n", toolErr.Message)
        case "timeout":
            fmt.Printf("⏱️  Timeout Error: %s\n", toolErr.Message)
        }

        // Display suggestions
        for _, suggestion := range toolErr.Suggestions {
            fmt.Printf("💡 %s\n", suggestion)
        }
    } else {
        fmt.Printf("❌ Error: %v\n", err)
    }
}
```

## What We Tried (And Why It Didn't Work)

### Attempt 1: Go-style tuple destructuring in TypeScript

```typescript
type GoStyleResult<T, E = string> = [E | null, T | null];

// This doesn't work because TypeScript can't narrow tuple relationships
const [error, data] = await getRepoInfo("owner/repo");
if (error) {
  // TypeScript still thinks 'data' could be null here ❌
  console.log(data.name); // Error: possibly null
}
```

### Attempt 2: Go-style object with error/data fields in TypeScript

```typescript
type AlmostGoStyle<T, E = string> =
  | { data: T; error: null }
  | { data: null; error: E };

// This should work in theory, but TypeScript's control flow analysis
// doesn't always recognize the relationship between fields
const result = await getRepoInfo("owner/repo");
if (result.error) {
  // Sometimes TypeScript still thinks result.data could be null ❌
}
```

### Attempt 3: TypeScript Result patterns in Go

```go
// This feels unnatural in Go
type TypeScriptStyleResult[T any] struct {
    Success bool   `json:"success"`
    Data    *T     `json:"data,omitempty"`
    Error   string `json:"error,omitempty"`
}

// Go idiom is cleaner:
func naturalGoStyle() (*Data, error) {
    // Multiple return values are more idiomatic
}
```

### Attempt 4: Cross-package method extension in Go (From Example 2)

```go
// This doesn't work - cannot add methods to external types
func (p *config.Project) Start() error {  // ❌ Compile error
    // config.Project is defined in different package
}

// Solution: Methods on coordinator type
func (m *Manager) StartProject(name string) error {  // ✅ Works
    // Manager coordinates project operations
}
```

**Learning**: Go's cross-package method restrictions enforce better architecture - composition over inheritance.

### Attempt 5: Global HTTP Error Handling (Phase 1.4 Lesson)

```go
// This doesn't scale - global error handler loses context
func globalHTTPErrorHandler(w http.ResponseWriter, err error) {
    // Lost context: what operation failed? what are valid alternatives?
    http.Error(w, err.Error(), http.StatusInternalServerError)
}

// Better: Context-specific error handling
func (d *Daemon) handleStart(w http.ResponseWriter, req DaemonRequest) {
    if req.Name == "" {
        // Specific error with context and suggestions
        res := StartResponse{
            BaseResponse: BaseResponse{
                Success: false,
                Error:   "name of the project flag is missing",
            },
        }
        SendJSONResponse(w, res, http.StatusBadRequest)
        return
    }
}
```

**Learning**: Context-specific error handling provides better user experience than generic handlers.

## Key Insights

### Rust

- **Pattern matching is powerful** but TypeScript doesn't have it
- **match expressions** force you to handle all cases
- **Compiler enforces** exhaustive error handling
- **Type system guarantees** safety

### Go

- **Simple, explicit error checking** with multiple returns
- **`if err != nil`** is the idiomatic pattern
- **Very clear control flow**
- **No type narrowing needed** - if no error, data is guaranteed valid
- **Perfect for MCP client reliability** - explicit error handling at every step
- **Excellent for CLI applications** - clear error messages and exit codes
- **Error-first design** handles uncertain states better than boolean returns
- **Process management** requires sophisticated error handling and resource cleanup
- **Cross-package restrictions** enforce better architectural decisions
- **Command layer patterns** - NewFlagSet isolation, error delegation, user-friendly validation
- **Error context preservation** - Storing actual errors vs strings provides debugging capability
- **Zero value patterns** - Optional error fields automatically nil when not needed
- **Enum-like type safety** - String constants with custom types prevent invalid values
- **Professional CLI conventions** - Status symbols, conditional error display, summary statistics
- **HTTP server error handling** - Proper status codes with structured JSON responses
- **Distributed system complexity** - Error context must be preserved across process boundaries
- **Type safety with generics** - Union constraints prevent runtime type errors
- **Daemon process patterns** - Long-running state management with persistent error handling
- **Tool execution complexity** - Multiple error layers require careful categorization

### TypeScript

- **Need explicit boolean discriminators** for reliable narrowing
- **Discriminated unions work well** with boolean tags
- **Object properties more reliable** than tuple positions
- **Control flow analysis works best** with explicit conditions

## What Works Best in Each Language

- **Rust**: Use `Result<T, E>` with pattern matching - it's built for this
- **Go**: Use `(data, error)` pattern - simple and effective, especially for MCP clients and system tools
- **TypeScript**: Use `{ success: boolean }` discriminated unions - most reliable

## Why Each Approach Fits Its Language

- **Rust**: Strong type system + pattern matching = perfect for Result types
- **Go**: Simple semantics + multiple returns = natural error handling, ideal for system tools and process management
- **TypeScript**: Structural typing + control flow analysis = discriminated unions work best

## MCP-Specific Error Handling Guidelines

### For Go MCP Clients

1. **Always check connection status** before tool execution
2. **Validate tool arguments** before sending to server
3. **Provide detailed error context** including server name and tool name
4. **Handle partial failures gracefully** in multi-server workflows
5. **Map cross-language errors** appropriately (TypeScript → Go)
6. **Give users actionable error messages** with suggestions
7. **Use error-first design** for uncertain states vs boolean guessing
8. **Handle process lifecycle errors** with proper resource cleanup
9. **Preserve error context across HTTP boundaries** in daemon architectures
10. **Categorize errors by type** for appropriate handling strategies
11. **Use structured error types** for complex tool execution scenarios
12. **Implement retry and circuit breaker patterns** for resilient operation

### For TypeScript MCP Servers

1. **Return consistent Result<T, E> format** for Go client compatibility
2. **Include detailed error messages** that Go clients can display
3. **Use specific error codes** for different failure types
4. **Validate inputs thoroughly** and return clear validation errors

### For Cross-Language Compatibility

1. **Document error formats** clearly in MCP server specifications
2. **Use standard HTTP status codes** where applicable
3. **Include error recovery suggestions** in error messages
4. **Test error scenarios** across language boundaries

### For HTTP Daemon Architecture

1. **Map business logic errors to HTTP status codes** appropriately
2. **Use structured JSON error responses** with consistent format
3. **Preserve error context** from Manager layer through HTTP layer
4. **Implement type-safe response systems** with compile-time guarantees
5. **Handle different error categories** with appropriate user messages

### For Process Management and System Integration

1. **Use defer for resource cleanup** - processes, files, connections
2. **Handle system-level errors appropriately** - permissions, process states, signals
3. **Provide specific error context** - what operation failed and why
4. **Clean up state only after confirmed success** - avoid inconsistent state

### For Tool Execution (Phase 1.5)

1. **Distinguish error types** - connection vs validation vs execution vs timeout
2. **Provide contextual suggestions** for each error type
3. **Implement timeout handling** for long-running tool operations
4. **Use structured error types** with relevant context information
5. **Display errors appropriately** based on CLI vs API usage

This comprehensive error handling approach ensures reliable MCP client operations while maintaining idiomatic patterns in each language and handling the complexities of system integration, HTTP communication, and distributed tool execution.
