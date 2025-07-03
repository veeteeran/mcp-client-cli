package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/mattn/go-isatty"
	"gopkg.in/yaml.v3"
)

func LoadConfig(configPath string) (Config, error) {
	fileData, fileError := os.ReadFile(configPath)
	var config Config

	if fileError != nil {
		defaultConfig := Config{
			Defaults: Defaults{
				Timeout:  10 * time.Second,
				LogLevel: "info",
				FailFast: false,
			},
			Projects: []Project{},
		}
		// File is missing - check if terminal
		if isatty.IsTerminal(os.Stdin.Fd()) {
			fmt.Println("Config missing, create one? (y/n)")

			userInput := ""
			_, inputError := fmt.Scanln(&userInput)

			if inputError != nil {
				return config, inputError
			}

			if userInput == "y" || userInput == "yes" {
				// Marshal it to YAML
				yamlData, marshallError := yaml.Marshal(defaultConfig)
				if marshallError != nil {
					return config, marshallError
				}

				// Owner: read + write (6 = 4+2)
				// Group: read only (4)
				// Others: read only (4)
				const filePermissions os.FileMode = 0644
				writeFileError := os.WriteFile("config.yaml", yamlData, filePermissions)
				if writeFileError != nil {
					return config, writeFileError
				}

				return defaultConfig, nil
			} else {
				return config, errors.New("user declined to create config")
			}
		} else {
			return defaultConfig, nil
		}
	}

	yamlError := yaml.Unmarshal(fileData, &config)

	if yamlError != nil {
		return config, yamlError
	}

	return config, nil
}
