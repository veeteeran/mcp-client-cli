package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"

	"github.com/viet/mcp-client-cli/examples/03-dev-assistant/internal/response"
)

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

		request := map[string]string{
			"command": "start",
			"name":    *name,
		}

		jsonData, _ := json.Marshal(request)
		jsonBody := bytes.NewReader(jsonData)

		resp, postError := http.Post("http://localhost:8080", "application/json", jsonBody)

		if postError != nil {
			fmt.Println("HTTP Post Error:", postError.Error())
			return
		}
		defer resp.Body.Close()

		var startResponse response.StartResponse
		if decodeError := json.NewDecoder(resp.Body).Decode(&startResponse); decodeError != nil {
			fmt.Println("JSON Decode Error:", decodeError.Error())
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

		request := map[string]string{
			"command": "stop",
			"name":    *name,
		}

		jsonData, _ := json.Marshal(request)
		jsonBody := bytes.NewReader(jsonData)

		resp, postError := http.Post("http://localhost:8080", "application/json", jsonBody)

		if postError != nil {
			fmt.Println("HTTP Post Error:", postError.Error())
			return
		}
		defer resp.Body.Close()

		var stopResponse response.StopResponse
		if decodeError := json.NewDecoder(resp.Body).Decode(&stopResponse); decodeError != nil {
			fmt.Println("JSON Decode Error:", decodeError.Error())
			return
		}

		if stopResponse.Success {
			fmt.Printf("✅ %s\n", stopResponse.Message)
		} else {
			fmt.Printf("❌ Error: %s\n", stopResponse.Error)
		}
	}
}
