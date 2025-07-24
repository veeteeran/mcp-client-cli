package github

import (
	"reflect"
	"testing"

	"github.com/viet/mcp-client-cli/internal/manager"
	"github.com/viet/mcp-client-cli/internal/request"
)

func TestNewForecastRequest(t *testing.T) {
	got := NewRepoInfoRequest("ownerName/repoName")
	want := request.DaemonRequest{
		Command: "tool",
		Name:    "github",
		Tool:    "get-repo-info",
		Parameters: map[string]interface{}{
			"repo": "ownerName/repoName",
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, wanted %+v", got, want)
	}
}

func TestNewRecentCommitsRequest(t *testing.T) {
	got := NewRecentCommitsRequest("ownerName/repoName")
	want := request.DaemonRequest{
		Command: "tool",
		Name:    "github",
		Tool:    "get-recent-commits",
		Parameters: map[string]interface{}{
			"repo": "ownerName/repoName",
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, wanted %+v", got, want)
	}
}

func TestNewSearchCodeRequest(t *testing.T) {
	query := "test query string"
	repo := "ownerName/repoName"
	language := "golang"
	path := "some/path"
	limit := 10

	got := NewSearchCodeRequest(query, repo, language, path, limit)
	want := request.DaemonRequest{
		Command: "tool",
		Name:    "github",
		Tool:    "search-code",
		Parameters: map[string]interface{}{
			"query":    query,
			"repo":     repo,
			"language": language,
			"path":     path,
			"limit":    limit,
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, wanted %+v", got, want)
	}
}

func TestNewPRRequest(t *testing.T) {
	repo := "ownerName/repoName"
	state := "open"
	sort := "created"
	direction := "desc"
	limit := 10

	got := NewPRRequest(repo, state, sort, direction, limit)
	want := request.DaemonRequest{
		Command: "tool",
		Name:    "github",
		Tool:    "get-pull-requests",
		Parameters: map[string]interface{}{
			"repo":      repo,
			"state":     state,
			"sort":      sort,
			"direction": direction,
			"limit":     limit,
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, wanted %+v", got, want)
	}
}

func TestNewRepoIssuesRequest(t *testing.T) {
	repo := "ownerName/repoName"
	state := "open"
	sort := "created"
	direction := "desc"
	limit := 10

	got := NewRepoIssuesRequest(repo, state, sort, direction, limit)
	want := request.DaemonRequest{
		Command: "tool",
		Name:    "github",
		Tool:    "list-issues",
		Parameters: map[string]interface{}{
			"repo":      repo,
			"state":     state,
			"sort":      sort,
			"direction": direction,
			"limit":     limit,
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, wanted %+v", got, want)
	}
}

func TestValidateRepoFormat_Error(t *testing.T) {
	tests := []struct {
		name          string
		repo          string
		expectedError string
	}{
		{
			name:          "forward slash does not exist",
			repo:          "repoNameownerName",
			expectedError: "repo must be in format 'owner/repo'",
		},
		{
			name:          "repo empty",
			repo:          "/ownerName",
			expectedError: "owner or repo is empty, must be in format 'owner/repo'",
		},
		{
			name:          "owner empty",
			repo:          "repoName/",
			expectedError: "owner or repo is empty, must be in format 'owner/repo'",
		},
		{
			name:          "contains whitespace",
			repo:          "repoName/owner Name",
			expectedError: "repo cannot contain spaces",
		},
		{
			name:          "contains tab",
			repo:          "repoName/owner\tName",
			expectedError: "repo cannot contain spaces",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRepoFormat(tt.repo)
			if err == nil {
				t.Errorf("expected error but got none")
			}
			if err.Error() != tt.expectedError {
				t.Errorf("expected error %q, got %q", tt.expectedError, err.Error())
			}
		})
	}
}

func TestValidateRepoParams_Success(t *testing.T) {
	repo := "repoOwner/repoName"
	params := map[string]interface{}{
		"repo": repo,
	}
	expected := manager.GitHubRepoParams{
		Repo: repo,
	}

	result, err := validateRepoParams(params)
	if err != nil {
		t.Errorf("expected no error but got: %v", err)
	}

	if result != expected {
		t.Errorf("got %+v, wanted %+v", result, expected)
	}
}
