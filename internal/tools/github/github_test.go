package github

import (
	"fmt"
	"reflect"
	"testing"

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
		params        map[string]interface{}
		expectedError string
	}{
		{
			name:          "forward slash does not exist",
			params:        map[string]interface{}{"repo": "repoNameownerName"},
			expectedError: "repo must be in format 'owner/repo'",
		},
		{
			name:          "repo empty",
			params:        map[string]interface{}{"repo": "/ownerName"},
			expectedError: "owner or repo is empty, must be in format 'owner/repo'",
		},
		{
			name:          "owner empty",
			params:        map[string]interface{}{"repo": "repoName/"},
			expectedError: "owner or repo is empty, must be in format 'owner/repo'",
		},
		{
			name:          "contains whitespace",
			params:        map[string]interface{}{"repo": "repoName/owner Name"},
			expectedError: "repo cannot contain spaces",
		},
		{
			name:          "contains tab",
			params:        map[string]interface{}{"repo": "repoName/owner\tName"},
			expectedError: "repo cannot contain spaces",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRepoParams(tt.params)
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

	err := validateRepoParams(params)
	if err != nil {
		t.Errorf("expected no error but got: %v", err)
	}
}

func TestValidateLimitParam_Error(t *testing.T) {
	str := "I am a string not float64"
	tests := []struct {
		name          string
		params        map[string]interface{}
		expectedError string
	}{
		{
			name:          "limit param not float64",
			params:        map[string]interface{}{"limit": str},
			expectedError: fmt.Sprintf("expected limit parameter to be type int but received %T", str),
		},
		{
			name:          "limit param less than 1",
			params:        map[string]interface{}{"limit": 0.00},
			expectedError: "limit parameter minimum is 1 and maximum is 100 but received 0",
		},
		{
			name:          "limit param greater than 100",
			params:        map[string]interface{}{"limit": 101.00},
			expectedError: "limit parameter minimum is 1 and maximum is 100 but received 101",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateLimitParam(tt.params)
			if err == nil {
				t.Errorf("expected error but got none")
			}
			if err.Error() != tt.expectedError {
				t.Errorf("expected error %q, got %q", tt.expectedError, err.Error())
			}
		})
	}
}

func TestValidateLimitParam_Success(t *testing.T) {
	tests := []struct {
		name   string
		params map[string]interface{}
	}{
		{
			name:   "limit param 1",
			params: map[string]interface{}{"limit": 1.00},
		},
		{
			name:   "limit param 100",
			params: map[string]interface{}{"limit": 100.00},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateLimitParam(tt.params)
			if err != nil {
				t.Errorf("expected no error but got: %v", err)
			}
		})
	}
}

func TestValidateStateParam_Error(t *testing.T) {
	boolean := true
	invalidParameter := "not open, closed, or all"
	tests := []struct {
		name          string
		params        map[string]interface{}
		expectedError string
	}{
		{
			name:          "state parameter not a string",
			params:        map[string]interface{}{"state": boolean},
			expectedError: fmt.Sprintf("expected state parameter to be type string but received type %T", boolean),
		},
		{
			name:          "state parameter not one of allowed values",
			params:        map[string]interface{}{"state": invalidParameter},
			expectedError: fmt.Sprintf("state parameter can be 'open', 'closed', or 'all' but received %s", invalidParameter),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateStateParam(tt.params)
			if err == nil {
				t.Errorf("expected error but got none")
			}
			if err.Error() != tt.expectedError {
				t.Errorf("expected error %q, got %q", tt.expectedError, err.Error())
			}
		})
	}
}

func TestValidateStateParam_Success(t *testing.T) {
	tests := []struct {
		name   string
		params map[string]interface{}
	}{
		{
			name:   "state param open",
			params: map[string]interface{}{"state": "open"},
		},
		{
			name:   "state param closed",
			params: map[string]interface{}{"state": "closed"},
		},
		{
			name:   "state param all",
			params: map[string]interface{}{"state": "all"},
		},
		{
			name:   "no state param given",
			params: map[string]interface{}{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateStateParam(tt.params)
			if err != nil {
				t.Errorf("expected no error but got: %v", err)
			}
		})
	}
}

func TestValidateSortParam_Error(t *testing.T) {
	invalidType := 1.23
	invalidParameter := "not created, updated, or comments"
	tests := []struct {
		name          string
		params        map[string]interface{}
		expectedError string
	}{
		{
			name:          "sort parameter not a string",
			params:        map[string]interface{}{"sort": invalidType},
			expectedError: fmt.Sprintf("expected sort parameter to be type string but received type %T", invalidType),
		},
		{
			name:          "sort parameter not one of allowed values",
			params:        map[string]interface{}{"sort": invalidParameter},
			expectedError: fmt.Sprintf("sort parameter can be 'created', 'updated', or 'comments' but received %s", invalidParameter),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSortParam(tt.params)
			if err == nil {
				t.Errorf("expected error but got none")
			}
			if err.Error() != tt.expectedError {
				t.Errorf("expected error %q, got %q", tt.expectedError, err.Error())
			}
		})
	}
}

func TestValidateSortParam_Success(t *testing.T) {
	tests := []struct {
		name   string
		params map[string]interface{}
	}{
		{
			name:   "sort param created",
			params: map[string]interface{}{"sort": "created"},
		},
		{
			name:   "sort param updated",
			params: map[string]interface{}{"sort": "updated"},
		},
		{
			name:   "sort param comments",
			params: map[string]interface{}{"sort": "comments"},
		},
		{
			name:   "no sort param given",
			params: map[string]interface{}{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSortParam(tt.params)
			if err != nil {
				t.Errorf("expected no error but got: %v", err)
			}
		})
	}
}

func TestValidateDirectionParam_Error(t *testing.T) {
	invalidType := 1.23
	invalidParameter := "not asc or desc"
	tests := []struct {
		name          string
		params        map[string]interface{}
		expectedError string
	}{
		{
			name:          "direction parameter not a string",
			params:        map[string]interface{}{"direction": invalidType},
			expectedError: fmt.Sprintf("expected direction parameter to be type string but received type %T", invalidType),
		},
		{
			name:          "direction parameter not one of allowed values",
			params:        map[string]interface{}{"direction": invalidParameter},
			expectedError: fmt.Sprintf("direction parameter can be 'asc' or 'desc' but received %s", invalidParameter),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDirectionParam(tt.params)
			if err == nil {
				t.Errorf("expected error but got none")
			}
			if err.Error() != tt.expectedError {
				t.Errorf("expected error %q, got %q", tt.expectedError, err.Error())
			}
		})
	}
}

func TestValidateDirectionParam_Success(t *testing.T) {
	tests := []struct {
		name   string
		params map[string]interface{}
	}{
		{
			name:   "direction param asc",
			params: map[string]interface{}{"direction": "asc"},
		},
		{
			name:   "direction param desc",
			params: map[string]interface{}{"direction": "desc"},
		},
		{
			name:   "no direction param given",
			params: map[string]interface{}{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDirectionParam(tt.params)
			if err != nil {
				t.Errorf("expected no error but got: %v", err)
			}
		})
	}
}

func TestValidateGitHubDomain_Error(t *testing.T) {
	invalidTool := "invalid-tool"
	expectedError := fmt.Sprintf("could not validate github params, tool %s does not exist", invalidTool)
	err := ValidateGitHubDomain(invalidTool, map[string]interface{}{})
	if err == nil {
		t.Errorf("expected error but got none")
	}
	if err.Error() != expectedError {
		t.Errorf("expected error %q, got %q", expectedError, err.Error())
	}
}
