package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/viet/mcp-client-cli/internal/manager"
	"github.com/viet/mcp-client-cli/internal/request"
	"github.com/viet/mcp-client-cli/internal/response"
	"github.com/viet/mcp-client-cli/internal/tools/github"
	"github.com/viet/mcp-client-cli/internal/tools/weather"
)

func sendPostRequest[T response.DaemonResponse](request request.DaemonRequest, response *T) error {
	jsonData, marshalError := json.Marshal(request)
	if marshalError != nil {
		return fmt.Errorf("failed to marshal request: %w", marshalError)
	}

	jsonBody := bytes.NewReader(jsonData)
	resp, postError := http.Post("http://localhost:8080", "application/json", jsonBody)

	if postError != nil {
		return fmt.Errorf("failed to send request: %w", postError)
	}

	defer resp.Body.Close()

	if decodeError := json.NewDecoder(resp.Body).Decode(&response); decodeError != nil {
		return fmt.Errorf("failed to decode response: %w", decodeError)
	}

	return nil
}

func handleWeatherTools() {
	if len(os.Args) < 4 {
		fmt.Println("No tool call given to dev-assistant")
		fmt.Println("Usage: dev-assistant <commmand> [server] [tool] [parameters]")
		return
	}

	tool := os.Args[3]

	switch tool {
	case "get-forecast":
		forecastFlag := flag.NewFlagSet("get-forecast", flag.ContinueOnError)

		latitude := forecastFlag.Float64("latitude", math.NaN(), "location in latitude for weather forecast")
		longitude := forecastFlag.Float64("longitude", math.NaN(), "location in longitude for weather forecast")

		parseFlagError := forecastFlag.Parse(os.Args[4:])
		if parseFlagError != nil {
			fmt.Println(parseFlagError.Error())
			return
		}

		_, forecastParamsError := weather.ValidateWeatherParams("get-forecast", map[string]interface{}{"latitude": *latitude, "longitude": *longitude})

		if forecastParamsError != nil {
			fmt.Printf("❌ Parameter Error: %s\n", forecastParamsError.Error())
			return
		}
		request := weather.NewForecastRequest(*latitude, *longitude)

		var toolResponse response.ToolResponse
		postRequestError := sendPostRequest(request, &toolResponse)
		if postRequestError != nil {
			fmt.Println("post request failed:", postRequestError.Error())
			return
		}

		if toolResponse.Success {
			for _, c := range toolResponse.Result.Content {
				fmt.Printf("✅ %s\n", c.Text)
			}
		} else {
			fmt.Printf("❌ Error: %s\n", toolResponse.Error)
		}
		return
	case "get-alerts":
		alertsFlag := flag.NewFlagSet("get-alerts", flag.ContinueOnError)

		state := alertsFlag.String("state", "", "two letter state abbreviation")
		parseFlagError := alertsFlag.Parse(os.Args[4:])
		if parseFlagError != nil {
			fmt.Println(parseFlagError.Error())
			return
		}

		request := weather.NewWeatherAlertRequest(*state)

		var toolResponse response.ToolResponse
		postRequestError := sendPostRequest(request, &toolResponse)
		if postRequestError != nil {
			fmt.Println("post request failed:", postRequestError.Error())
			return
		}

		if toolResponse.Success {
			for _, c := range toolResponse.Result.Content {
				fmt.Printf("✅ %s\n", c.Text)
			}
		} else {
			fmt.Printf("❌ Error: %s\n", toolResponse.Error)
		}
		return
	default:
		fmt.Printf("tool %s not configured for weather server", tool)
	}
}

func handleStatus(projectStatuses []manager.ProjectStatus) {
	responsive := 0
	unresponsive := 0
	stopped := 0

	for _, status := range projectStatuses {
		switch status.Status {
		case manager.StatusResponsive:
			fmt.Printf("✅ %s: responsive\n", status.ProjectName)
			responsive++
		case manager.StatusUnresponsive:
			fmt.Printf("❌ %s: unresponsive\n", status.ProjectName)
			if status.Error != nil {
				fmt.Printf("\terror: %s\n", status.Error.Error())
			}
			unresponsive++
		case manager.StatusStopped:
			fmt.Printf("⏹️  %s: stopped\n", status.ProjectName)
			stopped++
		}
		fmt.Println()
	}

	fmt.Printf("Summary: %d responsive, %d stopped, %d unresponsive\n",
		responsive, stopped, unresponsive)
}

func handleHealthResults(healthResults []manager.HealthResult) {
	healthyCount := 0

	for _, result := range healthResults {
		if result.IsHealthy {
			fmt.Printf("✅ %s: healthy\n", result.ProjectName)
			healthyCount++
		} else {
			fmt.Printf("❌ %s: unhealthy\n", result.ProjectName)
			fmt.Printf("\treason: %s\n", result.Reason)
		}
		fmt.Printf("\tchecked: %s\n\n", strings.Join(result.Checked, ", "))
	}

	fmt.Printf("Summary: %d/%d projects healthy\n", healthyCount, len(healthResults))
}

func handleGitHubTools() {
	if len(os.Args) < 4 {
		fmt.Println("No tool call given to dev-assistant")
		fmt.Println("Usage: dev-assistant <commmand> [server] [tool] [parameters]")
		return
	}

	tool := os.Args[3]

	switch tool {
	case "get-pull-requests":
		prFlag := flag.NewFlagSet("get-pull-requests", flag.ContinueOnError)
		repo := prFlag.String("repo", "", "GitHub repository formatted as owner/repo")
		state := prFlag.String("state", "", "Either open, closed, or all to filter by state (default: open)")
		limit := prFlag.Int("limit", 30, "Limit on results to returned for pull requests. Default 30 max 100")
		sort := prFlag.String("sort", "", "Either created, updated, popularity, or long-running to sort (default: created)")
		direction := prFlag.String("direction", "", "Direction to sort (default: desc)")

		parseFlagError := prFlag.Parse(os.Args[4:])
		if parseFlagError != nil {
			fmt.Println(parseFlagError.Error())
			return
		}

		request := github.NewPRRequest(*repo, *state, *sort, *direction, *limit)

		var toolResponse response.ToolResponse
		postRequestError := sendPostRequest(request, &toolResponse)
		if postRequestError != nil {
			fmt.Println("post request failed:", postRequestError.Error())
			return
		}

		if toolResponse.Success {
			for _, c := range toolResponse.Result.Content {
				fmt.Printf("✅ %s\n", c.Text)
			}
		} else {
			fmt.Printf("❌ Error: %s\n", toolResponse.Error)
		}
		return
	case "get-repo-info":
		repoFlag := flag.NewFlagSet("get-repo-info", flag.ContinueOnError)

		repo := repoFlag.String("repo", "", "GitHub repository formatted as owner/repo")

		parseFlagError := repoFlag.Parse(os.Args[4:])
		if parseFlagError != nil {
			fmt.Println(parseFlagError.Error())
			return
		}

		request := github.NewRepoInfoRequest(*repo)

		var toolResponse response.ToolResponse
		postRequestError := sendPostRequest(request, &toolResponse)
		if postRequestError != nil {
			fmt.Println("post request failed:", postRequestError.Error())
			return
		}

		if toolResponse.Success {
			for _, c := range toolResponse.Result.Content {
				fmt.Printf("✅ %s\n", c.Text)
			}
		} else {
			fmt.Printf("❌ Error: %s\n", toolResponse.Error)
		}
		return
	case "get-recent-commits":
		recentCommitsFlag := flag.NewFlagSet("get-recent-commits", flag.ContinueOnError)

		repo := recentCommitsFlag.String("repo", "", "GitHub repository formatted as owner/repo")

		parseFlagError := recentCommitsFlag.Parse(os.Args[4:])
		if parseFlagError != nil {
			fmt.Println(parseFlagError.Error())
			return
		}

		request := github.NewRecentCommitsRequest(*repo)

		var toolResponse response.ToolResponse
		postRequestError := sendPostRequest(request, &toolResponse)
		if postRequestError != nil {
			fmt.Println("post request failed:", postRequestError.Error())
			return
		}

		if toolResponse.Success {
			for _, c := range toolResponse.Result.Content {
				fmt.Printf("✅ %s\n", c.Text)
			}
		} else {
			fmt.Printf("❌ Error: %s\n", toolResponse.Error)
		}
		return
	case "list-issues":
		repoFlag := flag.NewFlagSet("list-issues", flag.ContinueOnError)
		repo := repoFlag.String("repo", "", "GitHub repository formatted as owner/repo")
		state := repoFlag.String("state", "", "Either open, closed, or all to filter by state (default: open)")
		limit := repoFlag.Int("limit", 30, "Limit on results to returned for pull requests. Default 30 max 100")
		sort := repoFlag.String("sort", "", "Either created, updated, popularity, or long-running to sort (default: created)")
		direction := repoFlag.String("direction", "", "Direction to sort (default: desc)")

		parseFlagError := repoFlag.Parse(os.Args[4:])
		if parseFlagError != nil {
			fmt.Println(parseFlagError.Error())
			return
		}

		request := github.NewRepoIssuesRequest(*repo, *state, *sort, *direction, *limit)

		var toolResponse response.ToolResponse
		postRequestError := sendPostRequest(request, &toolResponse)
		if postRequestError != nil {
			fmt.Println("post request failed:", postRequestError.Error())
			return
		}

		if toolResponse.Success {
			for _, c := range toolResponse.Result.Content {
				fmt.Printf("✅ %s\n", c.Text)
			}
		} else {
			fmt.Printf("❌ Error: %s\n", toolResponse.Error)
		}
		return
	case "search-code":
		searchCodeFlag := flag.NewFlagSet("search-code", flag.ContinueOnError)

		query := searchCodeFlag.String("query", "", "Search query")
		repo := searchCodeFlag.String("repo", "", "GitHub repository formatted as owner/repo")
		language := searchCodeFlag.String("language", "", "Programming language")
		path := searchCodeFlag.String("path", "", "Path to search in")
		limit := searchCodeFlag.Int("limit", 30, "Limit on results to returned in the search. Default 30 max 100")

		parseFlagError := searchCodeFlag.Parse(os.Args[4:])
		if parseFlagError != nil {
			fmt.Println(parseFlagError.Error())
			return
		}

		request := github.NewSearchCodeRequest(*query, *repo, *language, *path, *limit)

		var toolResponse response.ToolResponse
		postRequestError := sendPostRequest(request, &toolResponse)
		if postRequestError != nil {
			fmt.Println("post request failed:", postRequestError.Error())
			return
		}

		if toolResponse.Success {
			for _, c := range toolResponse.Result.Content {
				fmt.Printf("✅ %s\n", c.Text)
			}
		} else {
			fmt.Printf("❌ Error: %s\n", toolResponse.Error)
		}
		return
	default:
		fmt.Printf("tool %s not configured for github server\n", tool)

	}
}

func HandleClient() {
	if len(os.Args) < 2 {
		fmt.Println("No command given to dev-assistant")
		fmt.Println("Usage: dev-assistant <command> [flags]")
		return
	}
	command := os.Args[1]

	switch command {
	case "start":
		startFlag := flag.NewFlagSet("start", flag.ContinueOnError)

		name := startFlag.String("name", "", "Name of project to start")

		parseFlagError := startFlag.Parse(os.Args[2:])
		if parseFlagError != nil {
			fmt.Println(parseFlagError.Error())
			return
		}

		request := request.DaemonRequest{
			Command: "start",
			Name:    *name,
		}

		var startResponse response.StartResponse
		postRequestError := sendPostRequest(request, &startResponse)
		if postRequestError != nil {
			fmt.Println("post request failed:", postRequestError.Error())
			return
		}

		if startResponse.Success {
			fmt.Printf("✅ %s\n", startResponse.Message)
		} else {
			fmt.Printf("❌ Error: %s\n", startResponse.Error)
		}
	case "stop":
		stopFlag := flag.NewFlagSet("stop", flag.ContinueOnError)

		name := stopFlag.String("name", "", "Name of project to stop")

		parseFlagError := stopFlag.Parse(os.Args[2:])
		if parseFlagError != nil {
			fmt.Println(parseFlagError.Error())
			return
		}

		request := request.DaemonRequest{
			Command: "stop",
			Name:    *name,
		}

		var stopResponse response.StopResponse
		postRequestError := sendPostRequest(request, &stopResponse)
		if postRequestError != nil {
			fmt.Println("post request failed:", postRequestError.Error())
			return
		}

		if stopResponse.Success {
			fmt.Printf("✅ %s\n", stopResponse.Message)
		} else {
			fmt.Printf("❌ Error: %s\n", stopResponse.Error)
		}
	case "status":
		request := request.DaemonRequest{
			Command: "status",
		}

		var statusResponse response.StatusResponse
		postRequestError := sendPostRequest(request, &statusResponse)
		if postRequestError != nil {
			fmt.Println("post request failed:", postRequestError.Error())
			return
		}

		if statusResponse.Success {
			handleStatus(statusResponse.Projects)
		} else {
			fmt.Printf("❌ Error: %s\n", statusResponse.Error)
		}
	case "health":
		checkHealthFlag := flag.NewFlagSet("health", flag.ContinueOnError)

		timeout := checkHealthFlag.Duration("timeout", 20*time.Second, "Optional timeout for server health check")

		parseFlagError := checkHealthFlag.Parse(os.Args[2:])
		if parseFlagError != nil {
			fmt.Println(parseFlagError.Error())
			return
		}
		request := request.DaemonRequest{
			Command: "health",
			Parameters: map[string]interface{}{
				"timeout": timeout.String(),
			},
		}

		var healthResponse response.HealthResponse
		postRequestError := sendPostRequest(request, &healthResponse)
		if postRequestError != nil {
			fmt.Println("post request failed:", postRequestError.Error())
			return
		}

		if healthResponse.Success {
			handleHealthResults(healthResponse.Results)
		} else {
			fmt.Printf("❌ Error: %s\n", healthResponse.Error)
		}
	case "tool":
		serverName := os.Args[2]
		switch serverName {
		case "weather":
			handleWeatherTools()
		case "github":
			handleGitHubTools()
		default:
			fmt.Printf("server %s not configured\n", serverName)
		}
	case "orchestrate":
		if len(os.Args) < 3 {
			fmt.Println("No tools call given to orchestrate")
			fmt.Println("Usage: dev-assistant orchestrate [tools]")
			return
		}
		orchestrateFlag := flag.NewFlagSet("orchestrate", flag.ContinueOnError)
		toolFlag := orchestrateFlag.String("tools", "", "tool command")

		parseFlagError := orchestrateFlag.Parse(os.Args[2:])
		if parseFlagError != nil {
			fmt.Println(parseFlagError.Error())
			return
		}

		request := request.DaemonRequest{
			Command:  "orchestrate",
			ToolSpec: *toolFlag,
		}

		var orchestrateResponse response.OrchestrateResponse
		postRequestError := sendPostRequest(request, &orchestrateResponse)
		if postRequestError != nil {
			fmt.Println("post request failed:", postRequestError.Error())
			return
		}

		if orchestrateResponse.Success {
			for _, t := range orchestrateResponse.Results {
				fmt.Printf("✅ %s\n", t.Content[0].Text)
			}
		} else {
			fmt.Printf("❌ Error: %s\n", orchestrateResponse.Error)
		}

	case "list-tools":
		listToolsFlag := flag.NewFlagSet("list-tools", flag.ContinueOnError)

		serverName := listToolsFlag.String("name", "", "name of server to list tools")

		parseFlagError := listToolsFlag.Parse(os.Args[2:])
		if parseFlagError != nil {
			fmt.Println(parseFlagError.Error())
			return
		}

		request := request.DaemonRequest{
			Command: "list-tools",
			Name:    *serverName,
		}

		var listToolsResponse response.ListToolsResponse
		postRequestError := sendPostRequest(request, &listToolsResponse)
		if postRequestError != nil {
			fmt.Println("post request failed:", postRequestError.Error())
			return
		}

		if listToolsResponse.Success {
			for _, t := range listToolsResponse.Result.Tools {
				fmt.Printf("✅ %s\n", t.Name)
			}
		} else {
			fmt.Printf("❌ Error: %s\n", listToolsResponse.Error)
		}
	default:
		fmt.Printf("command %s not configured\n", command)
	}
}
