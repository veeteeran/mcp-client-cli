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
	"syscall"
	"time"

	"github.com/viet/mcp-client-cli/internal/config"
	"github.com/viet/mcp-client-cli/internal/manager"
	"github.com/viet/mcp-client-cli/internal/request"
	"github.com/viet/mcp-client-cli/internal/response"
)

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
		jsonData, _ := json.Marshal(request.DaemonRequest{Command: "daemon-stop"})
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
