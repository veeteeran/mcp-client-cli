package manager

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"

	"github.com/viet/mcp-client-cli/internal/config"
)

type Manager struct {
	config          *config.Config
	configSaver     func(*config.Config) error
	logger          *log.Logger
	runningProjects map[string]*exec.Cmd
}

func NewManager(config *config.Config, configSaver func(*config.Config) error, logger *log.Logger) *Manager {
	return &Manager{
		config:          config,
		configSaver:     configSaver,
		logger:          logger,
		runningProjects: make(map[string]*exec.Cmd),
	}
}

func (m *Manager) GetProjects() []config.Project {
	return m.config.Projects
}

func checkPathExists(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return fmt.Errorf("path '%s' does not exist", path)
	}

	return nil
}

func (m *Manager) AddProject(name string, path string, projectType string) error {
	for _, project := range m.config.Projects {
		if name == project.Name {
			return fmt.Errorf("project with name '%s' already exists", name)
		}
	}

	pathError := checkPathExists(path)
	if pathError != nil {
		return pathError
	}

	newProject := config.Project{
		Name: name,
		Path: path,
		Type: projectType,
	}

	// Copy the original config in case save fails
	configCopy := *m.config
	configCopy.Projects = make([]config.Project, len(configCopy.Projects))
	copy(configCopy.Projects, m.config.Projects)
	configCopy.Projects = append(configCopy.Projects, newProject)

	saveError := m.configSaver(&configCopy)
	if saveError != nil {
		return saveError
	}

	m.config = &configCopy

	m.logger.Printf("Successfully added project '%s' (type: %s) at %s", name, projectType, path)
	return nil
}

func (m *Manager) CheckHealth(timeout time.Duration) []HealthResult {
	heathResults := CheckMCPServerHealth(m.config.Projects, timeout, m.logger)

	return heathResults
}
