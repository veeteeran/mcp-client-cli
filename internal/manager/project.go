package manager

import (
	"errors"
	"fmt"
	"syscall"
	"time"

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

	connection, startServerError := StartServer(project, m.logger)
	if startServerError != nil {
		return startServerError
	}

	initializeServerError := InitializeServer(connection, m.logger)
	if initializeServerError != nil {
		return initializeServerError
	}

	m.runningProjects[name] = &connection
	m.logger.Printf("Process alive after storing in map: %v", connection.Cmd.Process.Signal(syscall.Signal(0)) == nil)

	if connection.Cmd.Process.Signal(syscall.Signal(0)) == nil {
		m.logger.Printf("Process still alive before return")
	} else {
		m.logger.Printf("Process DEAD before return")
	}

	return nil
}

func (m *Manager) StopProject(name string) error {
	connection, exists := m.runningProjects[name]
	if !exists {
		return fmt.Errorf("project with name '%s' is not running", name)
	}

	var stopProjectErrors []error
	closeStdinError := connection.Stdin.Close()
	if closeStdinError != nil {
		m.logger.Printf("Failed to close server %s Error:%v\n", name, closeStdinError)
		stopProjectErrors = append(stopProjectErrors, closeStdinError)
	}

	closeStdoutError := connection.Stdout.Close()
	if closeStdoutError != nil {
		m.logger.Printf("Failed to close server %s: Error:%v\n", name, closeStdoutError)
		stopProjectErrors = append(stopProjectErrors, closeStdoutError)
	}

	time.Sleep(2 * time.Second)

	status := m.CheckProjectRunning(name)
	if status.IsRunning {
		m.logger.Println("Sending SIGTERM")

		sigTermError := connection.Cmd.Process.Signal(syscall.SIGTERM)
		if sigTermError != nil {
			m.logger.Printf("Failed to close server %s Error:%v\n", name, sigTermError)
			stopProjectErrors = append(stopProjectErrors, sigTermError)
		}

		time.Sleep(2 * time.Second)

		afterSigterm := m.CheckProjectRunning(name)

		if afterSigterm.IsRunning {
			m.logger.Println("Sending SIGKILL")

			processKillError := connection.Cmd.Process.Kill()
			if processKillError != nil {
				m.logger.Printf("Failed to close server %s Error:%v\n", name, processKillError)
				stopProjectErrors = append(stopProjectErrors, processKillError)
			}

			time.Sleep(2 * time.Second)
		}
	}

	if len(stopProjectErrors) > 0 {
		return errors.Join(stopProjectErrors...)
	}

	finalStatus := m.CheckProjectRunning(name)
	if finalStatus.IsRunning {
		return fmt.Errorf("project with name '%s' did not stop", name)
	}

	// The project is no longer running, remove from map
	delete(m.runningProjects, name)

	return nil
}

func (m *Manager) CheckProjectRunning(name string) ProjectStatus {
	connection, exists := m.runningProjects[name]
	if !exists {
		return ProjectStatus{ProjectName: name, IsRunning: false, Status: StatusStopped}
	}

	signalError := connection.Cmd.Process.Signal(syscall.Signal(0))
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
