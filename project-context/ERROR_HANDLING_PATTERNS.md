# Error Handling Patterns: TypeScript vs Go vs Rust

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

#### Health Checking with Complex Error Scenarios (From health.go)

```go
// MCP protocol health checking with comprehensive error handling
func checkMCPHandshake(project config.Project) HealthResult {
    parts := strings.Split(project.Command, " ")
    cmd := exec.Command(parts[0], parts[1:]...)
    
    // Process setup with resource cleanup
    stdin, stdinPipeError := cmd.StdinPipe()
    if stdinPipeError != nil {
        return HealthResult{
            ProjectName: project.Name, 
            IsHealthy: false, 
            Reason: stdinPipeError.Error(), 
            Checked: []string{"path exists", "handshake"},
        }
    }
    defer stdin.Close()
    
    stdout, stdoutPipeError := cmd.StdoutPipe()
    if stdoutPipeError != nil {
        return HealthResult{
            ProjectName: project.Name,
            IsHealthy: false,
            Reason: stdoutPipeError.Error(),
            Checked: []string{"path exists", "handshake"},
        }
    }
    defer stdout.Close()
    
    // Process execution with cleanup
    cmdStartError := cmd.Start()
    if cmdStartError != nil {
        return HealthResult{
            ProjectName: project.Name,
            IsHealthy: false,
            Reason: cmdStartError.Error(),
            Checked: []string{"path exists", "handshake"},
        }
    }
    defer cmd.Process.Kill()
    
    // MCP protocol communication with error handling
    initializeRequest := `{"jsonrpc": "2.0", "id": 1, "method": "initialize", ...}`
    _, initializeRequestWriteError := stdin.Write([]byte(initializeRequest + "\n"))
    if initializeRequestWriteError != nil {
        return HealthResult{
            ProjectName: project.Name,
            IsHealthy: false,
            Reason: initializeRequestWriteError.Error(),
            Checked: []string{"path exists", "handshake"},
        }
    }
    
    // JSON parsing with error handling
    initializeReadBuffer := make([]byte, 1024)
    n, stdoutReadError := stdout.Read(initializeReadBuffer)
    if stdoutReadError != nil {
        return HealthResult{
            ProjectName: project.Name,
            IsHealthy: false,
            Reason: stdoutReadError.Error(),
            Checked: []string{"path exists", "handshake"},
        }
    }
    
    var initializeResponse response
    unmarshalError := json.Unmarshal(initializeReadBuffer[:n], &initializeResponse)
    if unmarshalError != nil {
        return HealthResult{
            ProjectName: project.Name,
            IsHealthy: false,
            Reason: unmarshalError.Error(),
            Checked: []string{"path exists", "handshake"},
        }
    }
    
    // Protocol-level error handling
    if initializeResponse.Error != nil {
        errorString := string(*initializeResponse.Error)
        return HealthResult{
            ProjectName: project.Name,
            IsHealthy: false,
            Reason: errorString,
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
```

**Complex error handling patterns demonstrated**:
- **Resource management**: `defer` cleanup for pipes and processes
- **Layer-specific errors**: System errors vs protocol errors vs application errors
- **Consistent error structure**: All failures return same HealthResult format
- **Error context preservation**: Include what was being attempted when failure occurred
- **Early returns**: Fail fast with specific error information
- **JSON protocol errors**: Handle both parsing errors and application-level protocol errors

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

### Core MCP Client Operations

```go
// MCP Client with robust error handling
type MCPClient struct {
    serverName string
    transport  Transport
    tools      []Tool
    connected  bool
}

// Connection management with clear error types
func (c *MCPClient) Connect() error {
    if c.connected {
        return fmt.Errorf("client already connected to %s", c.serverName)
    }
    
    if err := c.transport.Connect(); err != nil {
        return fmt.Errorf("failed to connect to MCP server %s: %w", c.serverName, err)
    }
    
    tools, err := c.listAvailableTools()
    if err != nil {
        c.transport.Disconnect() // Cleanup on failure
        return fmt.Errorf("failed to list tools from %s: %w", c.serverName, err)
    }
    
    c.tools = tools
    c.connected = true
    return nil
}

// Tool execution with detailed error context
func (c *MCPClient) ExecuteTool(toolName string, args map[string]interface{}) (*ToolResult, error) {
    // Pre-flight checks
    if !c.connected {
        return nil, fmt.Errorf("client not connected to %s", c.serverName)
    }
    
    if !c.hasToolAvailable(toolName) {
        return nil, fmt.Errorf("tool %s not available on server %s", toolName, c.serverName)
    }
    
    // Input validation
    if err := c.validateToolArgs(toolName, args); err != nil {
        return nil, fmt.Errorf("invalid arguments for tool %s: %w", toolName, err)
    }
    
    // MCP protocol call with context
    result, err := c.callMCPServer(toolName, args)
    if err != nil {
        return nil, fmt.Errorf("MCP server %s tool %s failed: %w", c.serverName, toolName, err)
    }
    
    return result, nil
}
```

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

### CLI-Specific Error Handling

```go
// CLI error presentation with user-friendly messages
type CLIError struct {
    UserMessage string
    TechDetails error
    Suggestions []string
}

func (e *CLIError) Error() string {
    return e.UserMessage
}

// Handle different error types for CLI users
func handleCLIError(err error) {
    switch e := err.(type) {
    case *MCPConnectionError:
        fmt.Fprintf(os.Stderr, "❌ Cannot connect to %s server\n", e.ServerName)
        fmt.Fprintln(os.Stderr, "💡 Hint: Check if the server is running:")
        fmt.Fprintf(os.Stderr, "   cd %s && npm start\n", e.ServerPath)
        
    case *MCPToolNotFoundError:
        fmt.Fprintf(os.Stderr, "❌ Tool '%s' not available\n", e.ToolName)
        fmt.Fprintln(os.Stderr, "💡 Available tools:")
        for _, tool := range e.AvailableTools {
            fmt.Fprintf(os.Stderr, "   - %s\n", tool)
        }
        
    case *MCPValidationError:
        fmt.Fprintf(os.Stderr, "❌ Invalid arguments: %s\n", e.Message)
        if e.ExpectedSchema != "" {
            fmt.Fprintf(os.Stderr, "💡 Expected: %s\n", e.ExpectedSchema)
        }
        
    case *CLIError:
        fmt.Fprintf(os.Stderr, "❌ %s\n", e.UserMessage)
        for _, suggestion := range e.Suggestions {
            fmt.Fprintf(os.Stderr, "💡 %s\n", suggestion)
        }
        if debugMode {
            fmt.Fprintf(os.Stderr, "🔧 Technical details: %v\n", e.TechDetails)
        }
        
    default:
        fmt.Fprintf(os.Stderr, "❌ Error: %v\n", err)
    }
    
    os.Exit(1)
}

// Command execution with graceful error handling
func executeCommand(cmd *Command, args []string) {
    result, err := cmd.Execute(args)
    if err != nil {
        handleCLIError(err)
        return
    }
    
    // Format and display successful result
    fmt.Println(formatResult(result))
}
```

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

### For Process Management and System Integration
1. **Use defer for resource cleanup** - processes, files, connections
2. **Handle system-level errors appropriately** - permissions, process states, signals
3. **Provide specific error context** - what operation failed and why
4. **Clean up state only after confirmed success** - avoid inconsistent state

This comprehensive error handling approach ensures reliable MCP client operations while maintaining idiomatic patterns in each language and handling the complexities of system integration and process management.