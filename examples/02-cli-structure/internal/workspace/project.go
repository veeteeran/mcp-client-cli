package workspace

import (
	"fmt"
	"os/exec"
	"strings"
	"syscall"

	"github.com/viet/mcp-client-cli/internal/config"
)

type ProjectStatusType string

const (
	StatusResponsive   ProjectStatusType = "responsive"
	StatusUnresponsive ProjectStatusType = "unresponsive"
	StatusStopped      ProjectStatusType = "stopped"
)

type ProjectStatus struct {
	ProjectName string
	IsRunning   bool
	Status      ProjectStatusType
	Error       error
}

func findProject(name string, projects []config.Project) (config.Project, error) {
	for _, project := range projects {
		if name == project.Name {
			return project, nil
		}
	}

	return config.Project{Name: name, Path: "", Type: "", Command: "", Mode: "", Description: ""}, fmt.Errorf("project with name '%s' does not exist", name)
}

func (m *Manager) StartProject(name string) error {
	// Check if project already running
	if _, exists := m.runningProjects[name]; exists {
		return fmt.Errorf("project with name '%s' is already running", name)
	}

	projects := m.GetProjects()
	project, findProjectError := findProject(name, projects)
	if findProjectError != nil {
		return findProjectError
	}

	parts := strings.Split(project.Command, " ")
	cmd := exec.Command(parts[0], parts[1:]...)
	// Run the command from the given path
	cmd.Dir = project.Path
	cmdStartError := cmd.Start()
	if cmdStartError != nil {
		return cmdStartError
	}

	m.runningProjects[name] = cmd

	return nil
}

func (m *Manager) StopProject(name string) error {
	cmd, exists := m.runningProjects[name]
	if !exists {
		return fmt.Errorf("project with name '%s' is not running", name)
	}

	processKillError := cmd.Process.Kill()
	if processKillError != nil {
		return processKillError
	}

	// The project is no longer running, remove from map
	delete(m.runningProjects, name)

	return nil
}

func (m *Manager) CheckProjectRunning(name string) ProjectStatus {
	cmd, exists := m.runningProjects[name]
	if !exists {
		return ProjectStatus{ProjectName: name, IsRunning: false, Status: StatusStopped}
	}

	signalError := cmd.Process.Signal(syscall.Signal(0))
	if signalError != nil {
		return ProjectStatus{ProjectName: name, IsRunning: true, Status: StatusUnresponsive, Error: signalError}
	}

	return ProjectStatus{ProjectName: name, IsRunning: true, Status: StatusResponsive}
}

func (m *Manager) GetProjectStatus() []ProjectStatus {
	projects := m.GetProjects()
	var statuses []ProjectStatus
	for _, project := range projects {
		projectStatus := m.CheckProjectRunning(project.Name)
		statuses = append(statuses, projectStatus)
	}

	return statuses
}
