package config

import "time"

type Config struct {
	Defaults Defaults  `yaml:"defaults"`
	Projects []Project `yaml:"projects"`
}

type Defaults struct {
	Timeout  time.Duration `yaml:"timeout"`
	LogLevel string        `yaml:"log_level"`
	FailFast bool          `yaml:"fail_fast"`
}

type Project struct {
	Name        string `yaml:"name"`
	Path        string `yaml:"path"`
	Type        string `yaml:"type"`
	Command     string `yaml:"command"`
	Mode        string `yaml:"mode"`
	Description string `yaml:"description"`
}
