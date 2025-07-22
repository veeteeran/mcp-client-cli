# Phase 2 Development Plan: Claude Integration & Dashboard Enhancement

## Immediate Focus (Current Session Priority)

**Primary Goal**: Proof of concept for Claude synthesis value  
**Current Question**: Can Claude turn MCP orchestration results into more valuable insights than raw data?  
**Testing Approach**: Manual proof-of-concept before building API integration  
**Status**: Ready to begin Claude integration experiments

**Next Actions**:

1. Run current orchestration to get sample data (weather + GitHub)
2. Test Claude synthesis manually with different prompt approaches
3. Evaluate whether synthesis provides actionable value over raw results
4. If valuable → proceed with Claude API client implementation
5. If not valuable → explore different data combinations or prompting strategies

**Success Criteria for Proof of Concept**:

- Claude synthesis is more useful than scanning raw orchestration results
- Analysis provides actionable recommendations or insights
- Time saved or decisions improved through AI synthesis
- Clear path forward for API integration

---

## Current Project Status ✅

**Completed Foundation (Beyond Original Phase 1 Scope):**

- ✅ Multi-server orchestration with weather + GitHub servers working simultaneously
- ✅ HTTP daemon architecture with persistent MCP connections
- ✅ Schema-driven validation using real MCP server tool definitions
- ✅ Type-safe response system with generics and union constraints
- ✅ Graceful shutdown with signal handling and coordinated connection cleanup
- ✅ Production-ready error handling with structured HTTP responses
- ✅ Dynamic parameter parsing and type conversion
- ✅ Fail-fast orchestration with clean error feedback

**Current Capabilities:**

```bash
# Working multi-tool orchestration
go run main.go orchestrate --tools="weather:get-forecast latitude=31.7619 longitude=-106.485,github:list-issues repo=facebook/react state=open limit=5"

# All individual tools working
go run main.go tool weather get-forecast --latitude=31.7619 --longitude=-106.485
go run main.go tool github get-pull-requests --repo=facebook/react --state=open --limit=10

# Real-time health monitoring
go run main.go status
go run main.go health --timeout=10s
```

## Phase 2 Core Features

### 1. Claude API Integration

#### Week 1: Basic Claude Client Implementation

**Add Claude Client Package:**

```go
// internal/claude/client.go
type ClaudeClient struct {
    apiKey     string
    baseURL    string
    httpClient *http.Client
    logger     *log.Logger
}

type ClaudeRequest struct {
    Model     string    `json:"model"`
    Messages  []Message `json:"messages"`
    MaxTokens int       `json:"max_tokens"`
}

type ClaudeResponse struct {
    Content []Content `json:"content"`
    Usage   Usage     `json:"usage"`
}

func (c *ClaudeClient) SynthesizeResults(results []manager.ToolResult, prompt string) (string, error)
func (c *ClaudeClient) AnalyzeIntent(userQuery string, availableTools []manager.Tools) (ToolSuggestion, error)
```

**Enhanced Orchestration Response:**

```go
// Extend internal/response/response.go
type OrchestrateResponse struct {
    BaseResponse
    Results         []manager.ToolResult `json:"results"`
    ClaudeSynthesis string               `json:"synthesis,omitempty"`
    SynthesisPrompt string               `json:"prompt,omitempty"`
    ExecutionTime   time.Duration        `json:"execution_time,omitempty"`
}
```

**New CLI Command:**

```bash
# Enhanced orchestration with AI synthesis
go run main.go orchestrate --tools="weather:get-forecast latitude=31.7619 longitude=-106.485,github:list-issues repo=facebook/react state=open limit=5" --synthesize="Should I work outside today based on weather and React project priorities?"

# Output includes:
✅ Weather: 96°F, sunny, light winds
✅ GitHub: 5 open issues including 2 critical bugs
🤖 Claude Analysis: "Excellent outdoor weather conditions, but 2 critical React issues need immediate attention. Recommend: Handle critical bugs first (indoor, 1-2 hours), then outdoor work for non-critical tasks after 2pm when temperature drops to 89°F."
```

#### Week 2: Intelligent Prompting System

**Context-Aware Prompt Templates:**

```go
// internal/claude/prompts.go
type PromptTemplate struct {
    Name         string
    Description  string
    Template     string
    RequiredData []string
}

var PromptTemplates = map[string]PromptTemplate{
    "morning-brief": {
        Name: "Morning Brief",
        Template: `Analyze my morning data and provide work recommendations:

Weather: {{.Weather}}
GitHub Activity: {{.GitHub}}
Calendar: {{.Calendar}}

Provide:
1. Optimal work schedule based on weather
2. Priority GitHub issues to address
3. Best meeting times
4. Energy management recommendations`,
        RequiredData: []string{"weather", "github"},
    },
    "project-health": {
        Name: "Project Health Analysis",
        Template: `Analyze project health across multiple indicators:

Recent Commits: {{.Commits}}
Open Issues: {{.Issues}}
Pull Requests: {{.PullRequests}}
Code Search Results: {{.CodeSearch}}

Assess:
1. Development velocity trends
2. Technical debt indicators
3. Team collaboration patterns
4. Recommended actions`,
        RequiredData: []string{"github"},
    },
}
```

**Smart Prompt Selection:**

```go
// Automatically choose appropriate prompt based on tool combination
func (c *ClaudeClient) SelectPromptTemplate(toolResults []manager.ToolResult) (PromptTemplate, error)
func (c *ClaudeClient) RenderPrompt(template PromptTemplate, results []manager.ToolResult) (string, error)
```

#### Week 3: Smart Tool Selection (Intent Analysis)

**Intent-Based Command:**

```bash
# Let Claude decide which tools to use
go run main.go ask "How is the React ecosystem doing lately?"
# Claude might suggest: github:search-code query="React hooks", github:list-issues repo=facebook/react, github:get-recent-commits repo=facebook/react

go run main.go ask "Should I work outside today?"
# Claude suggests: weather:get-forecast, weather:get-alerts

go run main.go ask "What should I prioritize this morning?"
# Claude suggests: weather:get-forecast, github:list-issues (for your repos), calendar integration (future)
```

**Implementation:**

```go
// internal/claude/intent.go
type IntentAnalyzer struct {
    claudeClient *ClaudeClient
    toolCache    map[string][]manager.Tools
}

type ToolSuggestion struct {
    Intent      string                    `json:"intent"`
    Reasoning   string                    `json:"reasoning"`
    Suggested   []SuggestedTool          `json:"suggested_tools"`
    Confidence  float64                   `json:"confidence"`
}

type SuggestedTool struct {
    Server     string                 `json:"server"`
    Tool       string                 `json:"tool"`
    Parameters map[string]interface{} `json:"parameters"`
    Reason     string                 `json:"reason"`
}

func (ia *IntentAnalyzer) AnalyzeIntent(userQuery string) (ToolSuggestion, error)
func (ia *IntentAnalyzer) ExecuteSuggestion(suggestion ToolSuggestion) ([]manager.ToolResult, error)
```

#### Week 4: Advanced Synthesis & Pattern Analysis

**Multi-Dimensional Analysis:**

```go
// internal/claude/synthesis.go
type AdvancedSynthesis struct {
    Summary      string              `json:"summary"`
    Patterns     []DiscoveredPattern `json:"patterns"`
    Insights     []Insight          `json:"insights"`
    Recommendations []Recommendation `json:"recommendations"`
    FollowUp     []string           `json:"follow_up_questions"`
}

type DiscoveredPattern struct {
    Type        string  `json:"type"`        // "temporal", "correlation", "trend"
    Description string  `json:"description"`
    Confidence  float64 `json:"confidence"`
    Evidence    []string `json:"evidence"`
}

type Recommendation struct {
    Action     string `json:"action"`
    Priority   string `json:"priority"`    // "high", "medium", "low"
    Timeline   string `json:"timeline"`    // "immediate", "today", "this week"
    Rationale  string `json:"rationale"`
}
```

**Advanced Analysis Examples:**

```bash
go run main.go analyze --period="last-week" --synthesize="productivity-patterns"
# Claude analyzes: weather patterns vs commit patterns, issue resolution times, work scheduling optimization

go run main.go trends --tools="github:get-recent-commits,weather:get-forecast" --analyze="environment-productivity-correlation"
# Claude finds: "You're 23% more productive on cloudy days, commit more during 72-78°F temperatures"
```

### 2. Dashboard Implementation Options

#### Option A: Pure Go Web Interface (Minimal Scope)

**Architecture:**

```
CLI Commands ──→ HTTP Daemon ──→ MCP Servers
                      ↕
                 Web Interface
                 (Go html/template)
```

**Implementation:**

```go
// Extend internal/daemon/daemon.go
func (d *Daemon) handleWebDashboard(w http.ResponseWriter, r *http.Request)
func (d *Daemon) handleWebAPI(w http.ResponseWriter, r *http.Request)

// Add web assets
internal/web/
├── templates/
│   ├── dashboard.html
│   ├── orchestrate.html
│   └── results.html
├── static/
│   ├── style.css
│   └── dashboard.js
└── handlers.go
```

**Benefits:**

- Single binary deployment
- Leverages existing Go architecture
- Minimal external dependencies

**Limitations:**

- Basic UI capabilities
- Limited real-time features
- Less interactive than modern web apps

#### Option B: Next.js Frontend + Go API Backend (Recommended)

**Architecture:**

```
Next.js Dashboard ──HTTP API──→ Enhanced Go Daemon ──→ MCP Servers
(React/TypeScript)                   (JSON API)
```

**Go Backend Enhancements:**

```go
// Add CORS and web-friendly endpoints
func (d *Daemon) handleWebOrchestrate(w http.ResponseWriter, r *http.Request)
func (d *Daemon) handleWebToolList(w http.ResponseWriter, r *http.Request)
func (d *Daemon) handleWebClaudeSynthesize(w http.ResponseWriter, r *http.Request)
func (d *Daemon) handleWebSocketConnection(w http.ResponseWriter, r *http.Request)
```

**Next.js Dashboard Structure:**

```typescript
// dashboard/src/app/
├── page.tsx                    // Main dashboard
├── orchestrate/
│   ├── page.tsx               // Orchestration builder
│   └── components/
│       ├── ToolSelector.tsx   // Visual tool selection
│       ├── ParameterForm.tsx  // Auto-generated forms
│       └── ResultsPanel.tsx   // Real-time results
├── servers/
│   └── page.tsx               // Server status monitoring
├── claude/
│   └── page.tsx               // AI analysis interface
└── components/
    ├── ServerStatus.tsx       // Health monitoring widgets
    ├── WorkflowBuilder.tsx    // Drag-and-drop orchestration
    └── ClaudeChat.tsx         // Interactive AI assistance
```

**Key Dashboard Features:**

1. **Visual Orchestration Builder**

   - Drag-and-drop tool selection from your toolCache
   - Auto-generated parameter forms based on tool schemas
   - Visual workflow representation
   - Template saving and management

2. **Real-Time Execution Monitoring**

   - Live progress through orchestration steps
   - Results streaming as they arrive
   - Error visualization and recovery suggestions
   - Execution history and analytics

3. **AI Integration Interface**

   - Interactive Claude chat for intent analysis
   - Visual representation of AI reasoning
   - Prompt template management
   - Synthesis result exploration

4. **Server Health Dashboard**
   - Real-time connection status
   - Historical uptime tracking
   - Performance metrics visualization
   - Tool usage analytics

**Benefits:**

- Modern, interactive UI
- Real-time updates with WebSockets
- Leverages your existing solid backend
- Professional portfolio piece

**Implementation Timeline:**

- Week 1: Basic Next.js setup + API integration
- Week 2: Orchestration builder interface
- Week 3: Real-time features and Claude integration
- Week 4: Polish, testing, deployment

#### Option C: Hybrid Approach (Phased)

**Phase 2A:** Go web interface for immediate functionality
**Phase 2B:** Next.js dashboard as separate project

**Benefits:**

- Immediate web access to your orchestration
- Learn from simple implementation before building complex UI
- Two portfolio pieces instead of one

### 3. Integration Points with Current Architecture

#### Enhanced Daemon Endpoints

```go
// Add to internal/daemon/daemon.go
type ClaudeDaemonRequest struct {
    DaemonRequest                    // Embed existing request
    Synthesize    bool   `json:"synthesize,omitempty"`
    SynthesisPrompt string `json:"synthesis_prompt,omitempty"`
    IntentQuery   string `json:"intent_query,omitempty"`
}

// New command handlers
case "claude-synthesize":
    d.handleClaudeSynthesis(w, req)
case "claude-intent":
    d.handleIntentAnalysis(w, req)
case "claude-suggest-tools":
    d.handleToolSuggestion(w, req)
```

#### Manager Integration

```go
// Add to internal/manager/manager.go
type Manager struct {
    // ... existing fields
    claudeClient *claude.ClaudeClient  // NEW
}

func NewManager(config *config.Config, configSaver func(*config.Config) error, logger *log.Logger, claudeClient *claude.ClaudeClient) *Manager

// New methods for AI integration
func (m *Manager) SynthesizeResults(results []ToolResult, prompt string) (claude.AdvancedSynthesis, error)
func (m *Manager) AnalyzeIntent(query string) (claude.ToolSuggestion, error)
```

## Remaining Work from GO_CLI_PROJECT_HANDOFF

### Phase 1.9: Production Readiness (To Complete)

**Connection Recovery Implementation:**

```go
// internal/manager/recovery.go
type ConnectionRecovery struct {
    maxRetries    int
    retryDelay    time.Duration
    healthCheck   time.Duration
}

func (m *Manager) RecoverConnection(serverName string) error
func (m *Manager) MonitorConnections(ctx context.Context)
```

**Enhanced Monitoring:**

```go
// internal/monitoring/metrics.go
type Metrics struct {
    RequestCounts    map[string]int64
    ResponseTimes    map[string][]time.Duration
    ErrorRates       map[string]float64
    ConnectionUptime map[string]time.Duration
}

func (m *Metrics) RecordRequest(server, tool string, duration time.Duration, success bool)
func (m *Metrics) GetHealthReport() HealthReport
```

### Phase 1.10: Multi-Server Orchestration (Already Complete! ✅)

Your current implementation already handles:

- ✅ Multi-server infrastructure working
- ✅ Cross-server workflows
- ✅ Data correlation between servers
- ✅ Workflow management via orchestration

### Phase 1.11: CLI Framework Migration (Optional/Future)

**Cobra Integration** (if desired):

- Enhanced command structure
- Shell completion
- Nested help system
- Professional CLI conventions

## Development Timeline

### Month 1: Core Claude Integration

- **Week 1:** Basic Claude client + synthesis
- **Week 2:** Intelligent prompting system
- **Week 3:** Intent analysis and tool suggestion
- **Week 4:** Advanced synthesis and patterns

### Month 2: Dashboard Implementation

- **Week 1:** Choose approach (Go web vs Next.js) + basic setup
- **Week 2:** Orchestration builder interface
- **Week 3:** Real-time monitoring and AI integration
- **Week 4:** Polish, testing, documentation

### Ongoing: Production Readiness

- Connection recovery implementation
- Enhanced monitoring and metrics
- Performance optimization
- Testing infrastructure

## Success Metrics

### Technical Achievements

- [ ] Claude API integration working with orchestration results
- [ ] Intent-based tool selection functional
- [ ] Advanced pattern analysis providing actionable insights
- [ ] Dashboard interface enhancing CLI capabilities (if implemented)
- [ ] Production-ready error recovery and monitoring

### Portfolio Demonstrations

- [ ] "AI-powered developer productivity orchestration"
- [ ] "Multi-server coordination with intelligent synthesis"
- [ ] "Intent-to-execution AI workflow automation"
- [ ] "Production-ready distributed system with monitoring"

### Daily Use Validation

- [ ] Morning briefing workflow saves 15+ minutes daily
- [ ] Project health analysis provides actionable insights
- [ ] Intent-based queries reduce command complexity
- [ ] Dashboard (if built) provides value over CLI for visual tasks

## Risk Mitigation

### Claude API Integration Risks

- **API limits/costs:** Implement local fallbacks, usage monitoring
- **Response quality:** Extensive prompt testing, validation
- **Reliability:** Graceful degradation when Claude unavailable

### Dashboard Development Risks

- **Scope creep:** Start with minimal viable dashboard
- **Integration complexity:** Build incrementally on existing API
- **Time investment:** Dashboard is enhancement, not requirement

## Next Session Priorities

1. **Confirm Phase 2 direction:** Claude integration priority order
2. **Dashboard approach decision:** Go web vs Next.js vs hybrid
3. **Environment setup:** Claude API access, development workflow
4. **First implementation:** Basic Claude client integration

This Phase 2 plan builds directly on your sophisticated orchestration foundation while adding the AI intelligence layer that transforms it into a truly agentic system.
