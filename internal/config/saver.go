package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

func SaveConfig(config *Config) error {
	yamlData, marshallError := yaml.Marshal(config)
	if marshallError != nil {
		return marshallError
	}

	// Owner: read + write (6 = 4+2)
	// Group: read only (4)
	// Others: read only (4)
	const filePermissions os.FileMode = 0644
	writeFileError := os.WriteFile("config.yaml", yamlData, filePermissions)
	if writeFileError != nil {
		return writeFileError
	}

	return nil
}
