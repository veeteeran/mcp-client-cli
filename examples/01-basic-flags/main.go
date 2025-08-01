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
	flag.IntVar(&timeout, "timeout", 1000, "Time in milliseconds before weather server stops query")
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

	if *server == "" || *tool == "" {
		fmt.Println("Error: Both -server and -tool flags are required")
		flag.Usage()
		os.Exit(1)
	}

	// Check if the server is weather
	if *server == "weather" {
		if location == "" {
			fmt.Println("Error: For the weather server the -location flag is required")
			flag.Usage()
			os.Exit(1)
		}
		fmt.Println("Checking location", location)
	}

	// Check if the server is github
	if *server == "github" {
		if repo == "" {
			fmt.Println("Error: For the github server the -repo flag is required")
			flag.Usage()
			os.Exit(1)
		}

		if !strings.Contains(repo, "/") {
			fmt.Println("Error: For the github server the -repo flag must be formatted as owner/repo")
			flag.Usage()
			os.Exit(1)
		}
		fmt.Println("Checking repo", repo)
	}

	if verbose {
		fmt.Printf("Validation passed for %s server\n", *server)
	}

	fmt.Println("This is the server flag with value", *server)
	fmt.Println("This is the tool flag with value", *tool)
}
