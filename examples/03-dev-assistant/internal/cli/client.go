package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"

	"github.com/viet/mcp-client-cli/examples/03-dev-assistant/internal/daemon"
	"github.com/viet/mcp-client-cli/examples/03-dev-assistant/internal/response"
	"github.com/viet/mcp-client-cli/internal/validation"
)

func sendPostRequest[T response.DaemonResponse](request daemon.DaemonRequest, response *T) error {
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

		latitude := forecastFlag.Float64("latitude", 0, "location in latitude for weather forecast")
		longitude := forecastFlag.Float64("longitude", 0, "location in longitude for weather forecast")

		parseFlagError := forecastFlag.Parse(os.Args[4:])
		if parseFlagError != nil {
			fmt.Println(parseFlagError.Error())
			return
		}

		forecastParamsError := validation.ValidateGetForecastParams(*latitude, *longitude)
		if forecastParamsError != nil {
			fmt.Printf("❌ Parameter Error: %s\n", forecastParamsError.Error())
			return
		}

		request := daemon.NewForecastRequest(*latitude, *longitude)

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

		request := daemon.NewWeatherAlertRequest(*state)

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
		// TODO: when tool/list implemented give what tools are available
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

		request := daemon.DaemonRequest{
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

		request := daemon.DaemonRequest{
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
	case "tool":
		serverName := os.Args[2]
		switch serverName {
		case "weather":
			handleWeatherTools()
		default:
			fmt.Printf("server %s not configured\n", serverName)
		}
	default:
		fmt.Printf("command %s not configured\n", command)
	}
}
