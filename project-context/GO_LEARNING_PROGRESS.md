# Go Learning Progress Summary

## Development Environment ✅

**Dev Container Setup**:

- Go 1.23 installed and working
- VS Code with Go extension
- zsh shell configured
- Package imports and tooling functional

**Project Structure**:

```
mcp-client-cli/
├── main.go
├── calculator/
│   └── financial.go
├── examples/
│   └── 01-basic-flags/
│       └── main.go
├── go.mod
└── .devcontainer/
```

## Go Module System ✅

**Module Initialization**:

```bash
go mod init github.com/viet/mcp-client-cli
```

**Key Concepts Learned**:

- `go.mod` is like `package.json` in TypeScript
- Module path serves as import prefix
- `go mod tidy` manages dependencies
- One directory = one package rule

## Package System ✅

**Package Structure**:

- `package main` - executable programs
- `package calculator` - library code
- Directory name matches package name

**Import Syntax**:

```go
import (
    "fmt"
    "github.com/viet/mcp-client-cli/calculator"
)
```

**Function Visibility**:

- `TipAmount()` - exported (capital letter, public)
- `tipAmount()` - unexported (lowercase, private)

## Variable Declarations ✅

**Three Ways to Declare Variables**:

```go
// Explicit type
var name string = "Alice"

// Type inference with var
var name = "Alice"

// Short declaration (preferred inside functions)
name := "Alice"
```

**Best Practices**:

- Use `:=` inside functions (80% of the time)
- Use `var` for package-level variables
- Use `var` when declaring without initializing

## Type System ✅

**Strict Type Safety**:

- No automatic type conversion
- `int` and `float64` can't be mixed without explicit conversion
- `float64(bill) * percentage` for type conversion

**Common Types**:

- `int` - integers
- `float64` - decimals (preferred for money)
- `string` - text
- `bool` - true/false

## Function Syntax ✅

**Basic Function Structure**:

```go
func FunctionName(param1 type1, param2 type2) returnType {
    // function body
    return value
}
```

**Multiple Return Values**:

```go
func TipAmount(bill float64, percentage float64) (float64, error) {
    return result, nil
}
```

## Error Handling ✅ - **KEY GO PATTERN**

**Go's Built-in Error Pattern**:

```go
// Function returns (result, error)
tip, err := calculator.TipAmount(50.0, 0.20)
if err != nil {
    fmt.Println("Error:", err)
    return
}
// Use tip here - err is nil, so success
```

**Error Creation**:

```go
// Static error message
err := errors.New("bill cannot be negative")

// Formatted error message
err := fmt.Errorf("bill amount %.2f cannot be negative", bill)
```

**Return Patterns**:

```go
// Error case
return 0, err           // Zero value + error

// Success case
return tipAmount, nil   // Result + no error
```

## Printf Formatting ✅

**Format Specifiers**:

- `%s` - string
- `%d` - integer
- `%f` - float
- `%.2f` - float with 2 decimal places (perfect for money)
- `%v` - any value (Go figures out the type)
- `\n` - newline

**Examples**:

```go
fmt.Printf("Tip: $%.2f\n", 12.50)     // Tip: $12.50
fmt.Printf("Name: %s, Age: %d\n", "Alice", 25)
```

## String Literals ✅

**Quote Rules**:

- Double quotes (`"`) for strings: `"Hello, world!"`
- Single quotes (`'`) for single characters: `'A'`
- Import statements always use double quotes: `import "fmt"`

## Go Development Workflow ✅

**Essential Commands**:

```bash
go run .              # Run main package in current directory
go run main.go        # Run specific file
go mod init <n>    # Initialize module
go mod tidy          # Clean up dependencies
```

## Advanced Go Data Types ✅

### Arrays vs Slices - Memory Management Mastery

**Key Insight**: Arrays are about compile-time memory allocation (like C), slices are dynamic wrappers.

**Array Syntax** (rarely used):

```go
// Fixed size - different sizes = different types
var arr3 [3]int = [3]int{1, 2, 3}    // Type: [3]int
var arr5 [5]int = [5]int{1, 2, 3, 4, 5}  // Type: [5]int - DIFFERENT TYPE!

// arr5 = arr3  // ❌ Compile error - different types
```

**Slice Syntax** (use 95% of the time):

```go
// Dynamic size - preferred approach
var numbers []int = []int{1, 2, 3}     // Dynamic
var names []string                     // Can grow/shrink
```

**When to Use Which**:

- **Arrays**: Fixed-size data (RGB colors, coordinates), C library integration
- **Slices**: Everything else - function parameters, API responses, general programming

### Slice Operations - Python-Like Syntax ✅

**Go slice syntax mirrors Python**:

```go
slice := []string{"a", "b", "c", "d", "e"}

fmt.Println(slice[1:])    // ["b", "c", "d", "e"] - from index 1 to end
fmt.Println(slice[:3])    // ["a", "b", "c"]     - from start to index 3
fmt.Println(slice[1:3])   // ["b", "c"]          // from index 1 to 3 (exclusive)
```

**Command-line argument parsing**:

```go
// Skip program name, get real arguments
args := os.Args[1:]  // Like Python: sys.argv[1:]

// If you run: ./dev-assistant weather --location=Austin
fmt.Println(os.Args[0])   // "./dev-assistant"     (program name)
fmt.Println(os.Args[1])   // "weather"             (first argument)
args := os.Args[1:]       // ["weather", "--location=Austin"]
```

### Slice Memory Safety - Critical for CLI Development ✅

**Problem**: Go slices share memory with original (unlike Python):

```go
original := []int{1, 2, 3, 4, 5}
sub := original[1:3]              // [2, 3] - shares memory!

sub[0] = 99                       // Modify the slice
fmt.Println(original)             // [1, 99, 3, 4, 5] - original changed!
```

**Solution**: Copy when you need to modify:

```go
// Method 1: Explicit copy
sub := make([]int, 2)
copy(sub, original[1:3])

// Method 2: append() to force copy
sub := append([]int{}, original[1:3]...)

// Method 3: Safe command-line argument processing
args := os.Args[1:]
safeCopy := append([]string{}, args...)  // Safe to modify
```

**CLI Usage Pattern**:

```go
func parseWeatherCommand(args []string) {
    // Copy to avoid modifying original os.Args
    safeCopy := append([]string{}, args...)

    // Now safe to modify for parsing
    for i, arg := range safeCopy {
        safeCopy[i] = strings.ToLower(arg)  // Normalize to lowercase
    }
}
```

## JSON Integration Fundamentals ✅

### Struct Tags for API Response Mapping

**The Problem**: Go naming (Capital) vs JSON naming (camelCase/snake_case)

```go
// Without struct tags - generates wrong JSON
type Person struct {
    Name string  // Would generate JSON: "Name" (capital N)
    Age  int     // Would generate JSON: "Age" (capital A)
}
```

**The Solution**: Struct tags map Go fields to JSON fields

```go
type Person struct {
    Name string `json:"name"`  // Maps Go "Name" ↔ JSON "name"
    Age  int    `json:"age"`   // Maps Go "Age" ↔ JSON "age"
}

// Now generates correct JSON: {"name":"Alice","age":25}
```

**Real MCP Server Integration Example**:

```go
// For parsing your TypeScript MCP server responses
type RepoInfo struct {
    Name        string  `json:"name"`
    Language    *string `json:"language"`    // *string for nullable fields
    Description *string `json:"description"`
}

// Handles TypeScript response like:
// {"name": "my-repo", "language": "TypeScript", "description": null}
```

**Struct tags are handled by `encoding/json` standard library package**.

## CLI Flag Package Fundamentals ✅ - Example 1 Complete

### Flag Declaration Patterns Mastered

**Pointer Return Syntax**:

```go
server := flag.String("server", "", "Name of the MCP server to test")
tool := flag.String("tool", "", "Name of the tool to test")

// Usage requires dereferencing
fmt.Printf("Server: %s, Tool: %s\n", *server, *tool)
```

**Variable Binding Syntax**:

```go
var location string
var timeout int
var verbose bool

func init() {
    flag.StringVar(&location, "location", "", "Location weather server will check")
    flag.IntVar(&timeout, "timeout", 1000, "Time in milliseconds before server timeout")
    flag.BoolVar(&verbose, "verbose", false, "Enable verbose output and diagnostic information")
}

// Usage is direct - no dereferencing needed
fmt.Printf("Location: %s, Timeout: %d\n", location, timeout)
```

**Mixed Approach Comparison**:

- **Pointer return**: More compact declaration, requires `*` for access
- **Variable binding**: Two-step declaration, cleaner usage syntax
- **`init()` function**: Go-specific automatic initialization pattern

### Flag Types Implemented

**Complete Type Coverage**:

- `flag.String()` / `flag.StringVar()` - text input (server, tool, location, repo)
- `flag.Int()` / `flag.IntVar()` - numeric input (timeout)
- `flag.Bool()` / `flag.BoolVar()` - boolean flags (verbose)

**Boolean Flag Behavior**:

```bash
# All equivalent ways to set boolean flag
./program -verbose
./program -verbose=true
./program -verbose true
```

### Advanced CLI Patterns Learned

**Required Flag Validation**:

```go
if *server == "" || *tool == "" {
    fmt.Println("Error: Both -server and -tool flags are required")
    flag.Usage()  // Show auto-generated help
    os.Exit(1)    // Exit with error code
}
```

**Conditional Server-Specific Validation**:

```go
if *server == "weather" {
    if location == "" {
        fmt.Println("Error: For the weather server the -location flag is required")
        flag.Usage()
        os.Exit(1)
    }
}

if *server == "github" {
    if repo == "" {
        fmt.Println("Error: For the github server the -repo flag is required")
        flag.Usage()
        os.Exit(1)
    }

    // Input format validation
    if !strings.Contains(repo, "/") {
        fmt.Println("Error: For the github server the -repo flag must be formatted as owner/repo")
        flag.Usage()
        os.Exit(1)
    }
}
```

**Professional CLI Error Handling Pattern**:

1. **Specific error message** - tell user exactly what's wrong
2. **Auto-generated help** - show proper usage with `flag.Usage()`
3. **Error exit code** - `os.Exit(1)` signals failure to shell

**Verbose Mode Implementation**:

```go
if verbose {
    fmt.Println("Verbose mode enabled")
    fmt.Printf("Parsed flags:\n\tserver: %s\n\ttool: %s\n\tlocation: %s\n\ttimeout: %d\n\trepo: %s\n",
        *server, *tool, location, timeout, repo)
}

// After validation succeeds
if verbose {
    fmt.Printf("Validation passed for %s server\n", *server)
}
```

### Key Insights from Example 1

**Flag Package Capabilities**:

- **Auto-generated help** - `flag.Usage()` creates help from descriptions
- **Multiple flag syntaxes** - supports `-flag=value` and `-flag value`
- **Type safety** - automatic conversion and validation
- **Professional patterns** - error handling that matches industry CLI tools

**Go-Specific Patterns**:

- **`init()` function** - automatic initialization before `main()`
- **Package-level variables** - shared across functions in same package
- **Pointer dereferencing** - `*variable` syntax for flag package returns

**MCP Preparation**:

- **Server identification** - handling different MCP server types
- **Tool specification** - targeting specific MCP tools
- **Parameter passing** - server-specific arguments (location, repo)
- **Validation logic** - ensuring proper input for MCP operations

### Working Example 1 Code

**Complete MCP Server Tester**:

```go
package main

import (
    "flag"
    "fmt"
    "os"
    "strings"
)

var location string
var timeout int
var repo string
var verbose bool

func init() {
    flag.StringVar(&location, "location", "", "Location weather server will check")
    flag.IntVar(&timeout, "timeout", 1000, "Time in milliseconds before server timeout")
    flag.StringVar(&repo, "repo", "", "Name of repo formatted owner/repo")
    flag.BoolVar(&verbose, "verbose", false, "Enable verbose output and diagnostic information")
}

func main() {
    server := flag.String("server", "", "Name of the MCP server to test")
    tool := flag.String("tool", "", "Name of the tool to test")

    flag.Parse()

    if verbose {
        fmt.Println("Verbose mode enabled")
        fmt.Printf("Parsed flags:\n\tserver: %s\n\ttool: %s\n\tlocation: %s\n\ttimeout: %d\n\trepo: %s\n",
            *server, *tool, location, timeout, repo)
    }

    // Validation logic with clear error messages...
}
```

**Usage Examples**:

```bash
# Weather server testing
./mcp-test -server="weather" -tool="get-forecast" -location="TX" -verbose

# GitHub server testing
./mcp-test -server="github" -tool="get-repo-info" -repo="owner/repo"

# Auto-generated help
./mcp-test -help
```

## Advanced CLI Structure ✅ - SaveConfig Complete

### Workspace Manager Core Implementation Complete ✅

**Advanced Go patterns mastered:**

- ✅ **Process Management**: `exec.Command`, working directories, signal handling
- ✅ **Advanced Map Operations**: `make(map[string]*exec.Cmd)`, existence checking, state tracking
- ✅ **Constructor Pattern**: `NewManager()` with dependency injection
- ✅ **Method Design**: Error-first APIs, cross-package architectural decisions
- ✅ **Concurrency**: Goroutines + channels for timeouts
- ✅ **Configuration Management**: YAML loading, hybrid detection
- ✅ **Configuration Persistence**: SaveConfig with copy-modify-save pattern

**Key Implementation Examples:**

```go
// Constructor with proper initialization and SaveConfig integration
func NewManager(config *config.Config, configSaver func(*config.Config) error, logger *log.Logger) *Manager {
    return &Manager{
        config:          config,
        configSaver:     configSaver,
        logger:          logger,
        runningProjects: make(map[string]*exec.Cmd), // Critical map initialization
    }
}

// Process lifecycle with state management
func (m *Manager) StartProject(name string) error {
    _, exists := m.runningProjects[name]
    if exists {
        return fmt.Errorf("project with name '%s' is already running", name)
    }
    
    parts := strings.Split(project.Command, " ")
    cmd := exec.Command(parts[0], parts[1:]...)
    cmd.Dir = project.Path
    
    cmdStartError := cmd.Start()
    if cmdStartError != nil {
        return cmdStartError
    }
    
    m.runningProjects[name] = cmd  // State tracking after success
    return nil
}

// AddProject with copy-modify-save pattern
func (m *Manager) AddProject(name string, path string, projectType string) error {
    // Copy the original config in case save fails
    configCopy := *m.config
    configCopy.Projects = make([]config.Project, len(configCopy.Projects))
    copy(configCopy.Projects, m.config.Projects)
    
    // Modify the copy
    newProject := config.Project{Name: name, Path: path, Type: projectType}
    configCopy.Projects = append(configCopy.Projects, newProject)

    // Save the modified copy
    saveError := m.configSaver(&configCopy)
    if saveError != nil {
        return saveError
    }

    // Update manager state only after successful save
    m.config = &configCopy
    return nil
}

// Concurrent health checking with timeout
func checkMCPServerHealthWithTimeout(project config.Project, timeout time.Duration) HealthResult {
    channel := make(chan HealthResult, 1)
    
    go func() {
        result := checkMCPHandshake(project)
        channel <- result
    }()
    
    select {
    case result := <-channel:
        return result
    case <-time.After(timeout):
        return HealthResult{/* timeout handling */}
    }
}
```

### Command Layer Complete Implementation ✅

**Command Layer Complete Implementation ✅:**
- ✅ `internal/commands/health.go` - Health checking with professional CLI formatting  
- ✅ `internal/commands/add.go` - Project addition with NewFlagSet pattern
- ✅ `internal/commands/status.go` - Status command handling with ProjectStatus design
- ✅ `internal/commands/start.go` - Start project command handler with explicit error handling
- ✅ `internal/commands/stop.go` - Stop project command handler with symmetric lifecycle operations

**Advanced Go Patterns from Command Work:**
- **NewFlagSet pattern**: Individual flag sets per command avoiding global conflicts
- **Error context preservation**: Storing actual errors vs string messages for debugging
- **Go zero values**: Automatic nil initialization for optional Error fields  
- **Enum-like constants**: String constants with custom types (ProjectStatusType)
- **Structured status vs health distinction**: Different terminology and data models
- **Explicit error handling**: Named error variables with context preservation
- **Flag naming consistency**: `--name` flag aligned with YAML configuration structure

**Configuration Management & Persistence ✅:**
- **SaveConfig implementation**: YAML marshaling with proper file permissions (0644)
- **Copy-modify-save pattern**: Transactional updates working in AddProject
- **Manager-SaveConfig integration**: Error handling and state updates complete

**What's completed for Example 2:**
- ✅ All command handlers implemented with consistent patterns
- ✅ SaveConfig with copy-modify-save pattern working
- ✅ Manager state management with config updates
- 🔄 **Main.go integration** - Basic structure started, needs completion

**Target commands for Example 2:**

```bash
./workspace-manager status                    # ✅ Handler ready
./workspace-manager add --name=proj --path=/path --type=mcp-server  # ✅ Handler ready
./workspace-manager health --timeout=5s       # ✅ Handler ready
./workspace-manager start --name=weather-server  # ✅ Handler ready
./workspace-manager stop --name=weather-server   # ✅ Handler ready
```

## Configuration Management & Persistence ✅ - Example 2 Complete

### YAML Integration and Struct Tags

- ✅ **YAML struct tags** - Go CamelCase ↔ YAML snake_case mapping
- ✅ **time.Duration parsing** - "10s", "5m", "1h" string → Go duration types
- ✅ **Marshal/Unmarshal cycle** - Go structs ↔ YAML files
- ✅ **Complex nested structures** - Config with Defaults and []Project slices

### Hybrid Interactive Configuration

- ✅ **Terminal detection** - Using go-isatty to detect interactive vs script mode
- ✅ **User prompting** - fmt.Scanln for y/n configuration creation
- ✅ **Graceful degradation** - Default configs for non-interactive environments
- ✅ **File creation** - os.WriteFile with proper permissions (0644)

### SaveConfig Implementation and Copy-Modify-Save Pattern

- ✅ **SaveConfig function** - YAML marshaling with proper file permissions
- ✅ **Copy-modify-save pattern** - Transactional updates in AddProject
- ✅ **Manager-SaveConfig integration** - Error handling and state updates working

**Go-Specific Learnings:**

**Memory Management and Copying:**
- **Shallow vs deep copy with slices** - Understanding that `configCopy := *m.config` copies the struct but shares the slice
- **Need to manually copy slices**: `make()` + `copy()` pattern for independent slice copies
- **Garbage collection behavior** - Old config gets cleaned up automatically when no longer referenced

**File I/O Patterns:**
- **`os.WriteFile()` with proper file permissions (0644)** - Owner read/write, group/others read-only
- **YAML marshaling with `yaml.Marshal()`** - Convert Go structs to YAML format
- **Error handling for file operations** - Distinguishing file system errors from marshaling errors

**Function Signatures and Interfaces:**
- **Matching function signatures** between what Manager expects and what you implement
- **`func(*config.Config) error` signature design decisions** - Pointer for efficiency, error return for safety
- **Type system enforcement** - Compiler catches signature mismatches between interface and implementation

**Architectural/Design Learnings:**

**Copy-Modify-Save Pattern:**
- **Transactional updates** - Either fully succeeds or original unchanged, no partial state corruption
- **Avoiding rollback complexity** by working on copies - Simpler than modify-in-place-then-rollback-on-failure
- **When to implement safety patterns vs keeping things simple** - Balance complexity against data safety needs

### Professional Configuration Patterns

- ✅ **Error handling sophistication** - File errors, YAML errors, user input errors
- ✅ **Round-trip verification** - Create config → save → load → verify integrity
- ✅ **Package organization** - Separate types.go and loader.go for clean architecture

## Cross-Language Pattern Recognition ✅

### Memory Management - C Connection

- **C arrays**: `int numbers[5]` - fixed size, stack allocated
- **Go arrays**: `var numbers [5]int` - same concept, compile-time size
- **Go slices**: `var numbers []int` - like C's malloc, but Go handles memory management

### Type Safety - TypeScript Connection

**Both provide compile-time type checking**:

```typescript
// TypeScript interface
interface Person {
  name: string;
  age: number;
}
// const alice: Person = {name: "Alice", age: "25"};  // ❌ Compile error
```

```go
// Go struct - very similar concept
type Person struct {
    Name string
    Age  int
}
// alice := Person{Name: "Alice", Age: "25"}  // ❌ Compile error
```

### Slice Syntax - Python Connection

- **Python**: `my_list[1:]`, `my_list[:3]`, `my_list[1:3]`
- **Go**: `slice[1:]`, `slice[:3]`, `slice[1:3]` - nearly identical syntax

### CLI Patterns - Industry Standard Connection

- **Git**: `git commit -m "message"` - similar flag patterns
- **Docker**: `docker run -p 8080:80 image` - same error handling conventions
- **Kubectl**: `kubectl get pods --namespace=default` - comparable help generation

### Process Management - Systems Programming Connection

- **Go exec package**: Similar to C's `fork()/exec()` but higher-level and safer
- **Process signals**: Unix signal concepts exposed through Go's syscall package
- **Working directories**: Like shell `cd` command but programmatically controlled
- **Resource management**: Go's defer pattern for cleanup similar to RAII in C++

## Real Code Written

**Complete Tip Calculator**:

```go
package calculator

import "fmt"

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
```

**SaveConfig Implementation**:

```go
func SaveConfig(config *Config) error {
    yamlData, marshallError := yaml.Marshal(config)
    if marshallError != nil {
        return marshallError
    }

    const filePermissions os.FileMode = 0644
    writeFileError := os.WriteFile("config.yaml", yamlData, filePermissions)
    if writeFileError != nil {
        return writeFileError
    }

    return nil
}
```

## Key Insights Gained

1. **Go is explicit and strict** - no automatic type conversions, clear error handling
2. **Package system is simple** - directory = package, capital = exported
3. **Error handling is idiomatic** - `if err != nil` pattern everywhere
4. **Multiple return values are powerful** - eliminates need for Result<T> types
5. **Development tooling is excellent** - VS Code integration, auto-formatting
6. **Project structure follows conventions** - consistent across Go projects
7. **Go slice syntax feels familiar** due to Python experience
8. **Memory management concepts transfer** from C programming background
9. **Type safety patterns similar** to TypeScript interface experience
10. **Standard library approach** reduces external dependencies vs JavaScript ecosystem
11. **Flag package provides professional CLI patterns** - auto-help, type safety, flexible syntax
12. **Variable binding vs pointer return trade-offs** - compact vs clean usage syntax
13. **Go's `init()` function is unique** - automatic initialization not found in other languages
14. **Process management is powerful but requires careful resource cleanup**
15. **Map operations need defensive programming** - nil maps cause panics
16. **Cross-package method restrictions enforce better architecture** - composition over inheritance
17. **Constructor pattern essential** for complex types with required initialization
18. **Error-first design leads to more reliable APIs** than trying to handle all cases
19. **Copy-modify-save pattern provides transactional safety** without rollback complexity
20. **Memory management understanding is crucial** for slice operations and garbage collection

## Next Learning Targets - Updated

### Immediate (Complete Example 2)

- **Complete main.go command routing** - Add all command cases with error handling
- **End-to-end Example 2 workflow** - functional workspace manager
- **Professional CLI user experience** - error handling, help text, exit codes

### After Example 2 Complete (Example 3)

- **Dev-assistant prototype** - apply workspace patterns to real MCP servers
- **MCP server integration** - weather and GitHub server communication
- **Cross-language tool execution** - Go client → TypeScript servers

### After Example 3 (Phase 1.2.5)

- **Cobra framework migration** - refactor flag-based CLI to subcommands
- Compare flag package limitations vs cobra benefits
- Industry-standard CLI patterns (used by kubectl, git, etc.)

### Future (Phase 1.3)

- Go MCP SDK integration
- Advanced multi-server orchestration patterns
- Production deployment considerations

## Progress Status

**Completed Learning Objectives**:

- ✅ Go syntax and basic types
- ✅ Go modules and package system
- ✅ Simple programs and development workflow
- ✅ Error handling patterns (`if err != nil`)
- ✅ Advanced data types (arrays, slices, maps)
- ✅ Slice operations and memory safety patterns
- ✅ Cross-language pattern recognition (C, TypeScript, Python similarities)
- ✅ JSON integration fundamentals (struct tags)
- ✅ **CLI flag package fundamentals** - Example 1 complete
- ✅ **Flag declaration patterns** - pointer return vs variable binding
- ✅ **Professional CLI validation** - required flags, conditional logic, error handling
- ✅ **CLI user experience patterns** - help generation, error messages, exit codes
- ✅ **Process management mastery** - exec.Command, process lifecycle, signal handling
- ✅ **Advanced map operations** - initialization, existence checking, state tracking
- ✅ **Go method design patterns** - cross-package limitations, constructor pattern, error-first design
- ✅ **Configuration management** - YAML integration, hybrid interactive setup
- ✅ **Concurrency fundamentals** - goroutines, channels, select statements for timeouts
- ✅ **Command layer patterns** - NewFlagSet, error context preservation, enum constants, explicit error handling
- ✅ **Configuration persistence** - SaveConfig with copy-modify-save pattern
- ✅ **Memory management** - shallow/deep copying, garbage collection understanding

**Current Status**: Example 2 SaveConfig complete, main.go basic routing started, needs completion

**Next Step**: Complete Example 2 by implementing full main.go command routing

**After Example 2**: Example 3 dev-assistant prototype applying workspace patterns to MCP servers

**Future**: Cobra framework migration, MCP SDK integration, production multi-server orchestration

---