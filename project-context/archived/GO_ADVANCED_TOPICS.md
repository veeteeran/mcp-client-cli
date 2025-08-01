# Go Advanced Topics - Future Reference

## Purpose

This document serves as a "parking lot" for advanced Go concepts encountered but not immediately needed for the current MCP CLI project. These topics may become relevant in later phases or future Go projects.

## Current Status

- **Phase 1.2**: ✅ Advanced Go patterns mastered (process management, maps, constructors, error handling)
- **Example 2**: 🔄 Core complete (workspace/, config/), CLI integration pending (commands/, main.go)
- **Ready for**: Complete Example 2 with command layer implementation
- **After Example 2**: Example 3 (dev-assistant), framework evaluation, MCP client integration
- **Future phases**: Concurrent programming for multi-server orchestration, advanced interfaces

## Channels and Goroutines (Concurrent Programming)

### Already Implemented (Example 2) ✅

```go
// Real working example from checkMCPServerHealthWithTimeout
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
            Checked:     []string{"path exists", "timeout occurred"},
        }
    }
}
```

**Patterns mastered:**

- ✅ **Channel creation**: `make(chan HealthResult, 1)` for buffered communication
- ✅ **Goroutine execution**: `go func()` for background operations
- ✅ **Select statements**: Choose between success and timeout channels
- ✅ **Timeout patterns**: `time.After()` for operation timeouts

### When More Advanced Concurrency Might Be Needed

- **Phase 1.4**: Calling multiple MCP servers simultaneously
- **Performance optimization**: Parallel API calls to weather + GitHub servers
- **Real-time features**: Live updates from multiple data sources

### Future Concurrent Use Cases

```go
// Future: Concurrent server calls for status command
func getStatusFromAllServers(servers []MCPServer) (StatusReport, error) {
    type serverResult struct {
        name string
        data interface{}
        err  error
    }

    resultChan := make(chan serverResult, len(servers))

    // Call servers concurrently
    for _, server := range servers {
        go func(s MCPServer) {
            data, err := s.GetStatus()
            resultChan <- serverResult{s.Name(), data, err}
        }(server)
    }

    // Collect results
    results := make(map[string]interface{})
    for i := 0; i < len(servers); i++ {
        result := <-resultChan
        if result.err == nil {
            results[result.name] = result.data
        }
    }

    return StatusReport{results}, nil
}
```

### Learning Resources to Revisit

- Go Tour: Goroutines and Channels
- "Concurrency is not parallelism" - Rob Pike talk
- Practice with worker pool patterns for multiple MCP servers

## Advanced Interfaces

### Future Relevance (After Example 2 Complete)

The workspace Manager pattern you've built will be ready to evolve into MCP client interfaces in Example 3:

```go
// Your current pattern - ready for interface extraction
type Manager struct {
    config          *config.Config
    configSaver     func(*config.Config)
    logger          *log.Logger
    runningProjects map[string]*exec.Cmd
}

// Current methods that could become interface
func (m *Manager) StartProject(name string) error
func (m *Manager) StopProject(name string) error
func (m *Manager) CheckProjectRunning(name string) error

// Future interface evolution for MCP servers
type MCPServerManager interface {
    StartServer(name string) error
    StopServer(name string) error
    CheckServerRunning(name string) error
    ExecuteTool(serverName, toolName string, args interface{}) (*Result, error)
    GetServerStatus(name string) (*ServerStatus, error)
}

// Multiple implementations
type LocalMCPManager struct {
    // Process-based servers (like your current implementation)
}

type RemoteMCPManager struct {
    // HTTP/network-based servers
}
```

### When Advanced Interfaces Become Useful

- **Reusable MCP client libraries**: Abstract different server types
- **Plugin architecture**: Support different MCP server implementations
- **Testing**: Mock MCP servers for unit tests
- **Multiple transport methods**: stdio, HTTP, WebSocket

### Interface Concepts to Explore Later

```go
// Interface for any MCP server client
type MCPClient interface {
    Connect() error
    ExecuteTool(name string, args map[string]interface{}) (*ToolResult, error)
    ListTools() ([]Tool, error)
    Disconnect() error
}

// Weather server implementation
type WeatherClient struct {
    manager *Manager  // Leverage your existing Manager pattern
}

func (w *WeatherClient) Connect() error {
    return w.manager.StartProject("weather-server")
}

func (w *WeatherClient) ExecuteTool(name string, args map[string]interface{}) (*ToolResult, error) {
    // Use established MCP protocol patterns from health.go
}
```

## Complex Pointer Operations

### Current Understanding (Already Sufficient) ✅

```go
// Pointers we already use effectively
type Manager struct {
    config          *config.Config        // Pointer to shared config
    runningProjects map[string]*exec.Cmd  // Pointers to process objects
}

// Constructor returns pointer for efficiency
func NewManager(config *config.Config, configSaver func(*config.Config), logger *log.Logger) *Manager

// Nullable JSON fields
type RepoInfo struct {
    Language *string `json:"language"`  // Nullable field from TypeScript servers
}
```

### Advanced Pointer Concepts (Still Deferred)

- Pointer arithmetic (rare in Go)
- Unsafe package operations
- Memory management with sync.Pool
- Custom allocators

### Why Still Deferring

- ✅ Go handles most memory management automatically
- ✅ CLI applications typically don't need manual memory optimization
- ✅ Current pointer usage is appropriate for the problem domain
- **Focus on functionality first, optimize later if needed**

## Reflection and Code Generation

### When This Might Be Needed

- **Dynamic MCP tool discovery**: Inspect server capabilities at runtime
- **Generic JSON handling**: Process unknown MCP response structures
- **Code generation**: Auto-generate client code from MCP schemas

### Current Approach (Sufficient) ✅

```go
// Explicit, type-safe JSON handling (from health.go)
type response struct {
    Error  *json.RawMessage `json:"error"`
    Result interface{}      `json:"result"`
    ID     int              `json:"id"`
}

var initializeResponse response
json.Unmarshal(initializeReadBuffer[:n], &initializeResponse)
```

### Advanced Reflection Example (Future)

```go
// Hypothetical: Dynamic tool execution
func executeDynamicTool(client interface{}, toolName string, args map[string]interface{}) {
    clientValue := reflect.ValueOf(client)
    method := clientValue.MethodByName(toolName)

    if !method.IsValid() {
        return fmt.Errorf("tool %s not found", toolName)
    }

    // Call method dynamically
    results := method.Call(convertArgs(args))
    // Handle results...
}
```

### Why Not Now

- ✅ Type safety is more important for learning
- ✅ Explicit code is easier to understand and debug
- ✅ Current JSON handling patterns work well for known MCP schemas
- **Add reflection only when you need true dynamic behavior**

## Advanced Error Handling Patterns

### Patterns Already Mastered (Example 2) ✅

```go
// Error-first design for uncertain states vs boolean returns
func (m *Manager) CheckProjectRunning(name string) error {
    // Returns error for uncertain states instead of false boolean
    cmd, exists := m.runningProjects[name]
    if !exists {
        return fmt.Errorf("project with name '%s' is not running", name)
    }

    // System-level verification
    signalError := cmd.Process.Signal(syscall.Signal(0))
    if signalError != nil {
        return signalError  // Return ambiguous state as error
    }

    return nil  // Confirmed running
}

// Resource cleanup with defer patterns
func (m *Manager) StopProject(name string) error {
    processKillError := cmd.Process.Kill()
    if processKillError != nil {
        return processKillError
    }

    // Clean up state only after successful operation
    delete(m.runningProjects, name)
    return nil
}

// Process management error handling
func checkMCPHandshake(project config.Project) HealthResult {
    stdin, stdinPipeError := cmd.StdinPipe()
    if stdinPipeError != nil {
        return HealthResult{/* specific error context */}
    }
    defer stdin.Close()  // Resource cleanup

    // Layer-specific error handling
    if initializeResponse.Error != nil {
        errorString := string(*initializeResponse.Error)
        return HealthResult{/* protocol error */}
    }
}
```

**Advanced patterns mastered:**

- ✅ **Error-first design**: Uncertain states return errors vs boolean guessing
- ✅ **Resource cleanup**: defer patterns for processes, pipes, connections
- ✅ **Process management errors**: System calls, signals, file operations
- ✅ **Specific error messages**: Context about what failed and why
- ✅ **State management**: Error isolation and consistency

### Advanced Error Patterns to Explore Later

```go
// Custom error types for MCP operations
type MCPError struct {
    Code    int
    Message string
    Server  string
    Tool    string
}

func (e *MCPError) Error() string {
    return fmt.Sprintf("MCP[%s:%s] %d: %s", e.Server, e.Tool, e.Code, e.Message)
}

// Error wrapping and unwrapping
func processServerError(err error, serverName string) error {
    var mcpErr *MCPError
    if errors.As(err, &mcpErr) {
        // Handle MCP-specific error with context
        return fmt.Errorf("server %s failed: %w", serverName, err)
    }

    return fmt.Errorf("unknown error from %s: %w", serverName, err)
}
```

### When These Become Useful

- Complex error handling across multiple servers
- Need to distinguish error types for recovery strategies
- Building libraries for other developers
- Advanced CLI error presentation with categorization

## Context Package (Timeouts and Cancellation)

### Basic Timeout Patterns Already Implemented ✅

You're already using effective timeout patterns with channels and select statements:

```go
// Current approach - works well for single operations
select {
case result := <-channel:
    return result
case <-time.After(timeout):
    return timeoutResult
}
```

### When Context Becomes Useful

- **Cancellation across multiple operations**: Stop all pending server calls
- **Request tracing**: Track operations across multiple servers
- **Complex timeout scenarios**: Different timeouts for different operations
- **HTTP client integration**: Most HTTP libraries expect context

### Context Usage (Future)

```go
// Future: API calls with cancellation
func callMCPServerWithContext(ctx context.Context, serverName, toolName string, args interface{}) (*Result, error) {
    // Create HTTP request with context
    req, err := http.NewRequestWithContext(ctx, "POST", serverURL, body)
    if err != nil {
        return nil, err
    }

    resp, err := client.Do(req)
    if err != nil {
        if errors.Is(err, context.DeadlineExceeded) {
            return nil, fmt.Errorf("server %s took too long to respond", serverName)
        }
        if errors.Is(err, context.Canceled) {
            return nil, fmt.Errorf("operation cancelled by user")
        }
        return nil, err
    }

    return parseResponse(resp)
}

// Usage with timeout and cancellation
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

result, err := callMCPServerWithContext(ctx, "weather", "get-forecast", args)
```

### Current Approach Sufficient For

- Single operation timeouts
- Process lifecycle management
- Basic CLI tool functionality

## Testing Patterns

### Current Level (Functional but Basic)

- ✅ Manual testing by running commands
- ✅ Real MCP server integration testing
- ✅ Working programs with error handling

### Advanced Testing to Explore (When Building Libraries)

```go
// Table-driven tests for MCP client
func TestMCPClient(t *testing.T) {
    tests := []struct {
        name     string
        server   string
        tool     string
        args     map[string]interface{}
        expected string
        wantErr  bool
    }{
        {"weather alerts", "weather", "get-alerts", map[string]interface{}{"state": "TX"}, "alerts", false},
        {"invalid state", "weather", "get-alerts", map[string]interface{}{"state": "XX"}, "", true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            manager := NewManager(testConfig, nil, testLogger)
            result, err := manager.ExecuteTool(tt.server, tt.tool, tt.args)

            if (err != nil) != tt.wantErr {
                t.Errorf("ExecuteTool() error = %v, wantErr %v", err, tt.wantErr)
                return
            }

            if result != nil && result.Content != tt.expected {
                t.Errorf("ExecuteTool() = %v, want %v", result.Content, tt.expected)
            }
        })
    }
}

// Mock MCP servers for testing
type MockMCPServer struct {
    responses map[string]string
    errors    map[string]error
}

func (m *MockMCPServer) ExecuteTool(name string, args map[string]interface{}) (*ToolResult, error) {
    if err, hasErr := m.errors[name]; hasErr {
        return nil, err
    }

    if response, ok := m.responses[name]; ok {
        return &ToolResult{Content: response}, nil
    }

    return nil, fmt.Errorf("tool not found: %s", name)
}
```

### When Testing Becomes Important

- Building reusable libraries for other developers
- Complex business logic that needs verification
- Integration with CI/CD pipelines
- Refactoring existing code with confidence

## Performance Optimization

### Current Approach (Appropriate) ✅

- ✅ Focus on correctness and learning
- ✅ Use Go's built-in performance (already quite good)
- ✅ Efficient patterns: proper map usage, minimal allocations
- **Don't optimize prematurely**

### Advanced Topics (Future)

- Profiling with `go tool pprof`
- Memory allocation optimization
- Benchmark testing
- Connection pooling for HTTP clients
- Worker pools for concurrent server calls

### When Performance Matters

- CLI becomes slow with large data sets
- Multiple concurrent users (if building web dashboard)
- Memory usage becomes problematic
- Response times affect user experience

## Decision Framework: When to Revisit These Topics

### Immediate Triggers ✅

- **Concrete use case appears**: "I need to call two servers at the same time"
- **Performance problem**: "The CLI is too slow"
- **Complexity management**: "I'm repeating a lot of similar code"
- **Framework limitations**: "Flag package can't handle this complexity"

### Don't Revisit Until ❌

- **Just for learning**: Avoid complexity without clear benefit
- **Premature optimization**: Get basic functionality working first
- **Following tutorials**: Stay focused on actual project needs
- **Feature creep**: Resist adding complexity without user value

### Current Phase Focus (Updated)

- ✅ **Advanced Go patterns mastered**: Process management, maps, constructors, error handling
- **Complete Example 2**: Command layer implementation using Manager patterns
- **Finish workspace manager**: Full CLI tool with commands/, main.go integration
- **Then Example 3**: Apply patterns to dev-assistant with real MCP servers
- **Framework evaluation**: Flag package limitations → cobra benefits (Example 3)

## Next Steps

**Immediate (Complete Example 2)**:

1. **Command layer**: Implement internal/commands/ using Manager patterns
2. **Main.go integration**: Wire Manager with CLI interface using NewManager()
3. **Complete workspace manager**: Functional CLI tool with all designed commands

**After Example 2 Complete (Example 3)**:

1. **Dev-assistant prototype**: Apply workspace patterns to real MCP client
2. **Framework decision**: Evaluate cobra based on flag package experience
3. **MCP integration**: Use established patterns for tool execution with real servers

**When ready to explore advanced topics**:

1. **Identify specific need**: What problem are you trying to solve?
2. **Start with documentation**: Official Go docs and examples
3. **Small experiments**: Create minimal test programs
4. **Apply incrementally**: Add complexity gradually to existing code
5. **Document learnings**: Update this file with insights and patterns

**Current priority**: Complete Example 2 workspace manager with command layer and main.go integration.
