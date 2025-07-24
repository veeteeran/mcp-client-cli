package github

import (
	"fmt"
	"strings"

	"github.com/viet/mcp-client-cli/internal/manager"
)

func validateRepoFormat(repo string) error {
	// Check for exactly one forward slash
	if strings.Count(repo, "/") != 1 {
		return fmt.Errorf("repo must be in format 'owner/repo'")
	}

	// Check both parts are non-empty
	parts := strings.Split(repo, "/")
	if parts[0] == "" || parts[1] == "" {
		return fmt.Errorf("owner or repo is empty, must be in format 'owner/repo'")
	}

	// Check for whitespace (spaces/tabs)
	if strings.Contains(repo, " ") || strings.Contains(repo, "\t") {
		return fmt.Errorf("repo cannot contain spaces")
	}

	return nil
}

func validateRepoParams(parameters map[string]interface{}) (manager.GitHubRepoParams, error) {
	repo, ok := parameters["repo"].(string)
	if !ok {
		return manager.GitHubRepoParams{}, fmt.Errorf("repo missing or invalid type")
	}

	if err := validateRepoFormat(repo); err != nil {
		return manager.GitHubRepoParams{}, err
	}

	return manager.GitHubRepoParams{
		Repo: repo,
	}, nil
}

func validateSearchCodeParams(parameters map[string]interface{}) (manager.SearchCodeParams, error) {
	query, ok := parameters["query"].(string)
	if !ok {
		return manager.SearchCodeParams{}, fmt.Errorf("query string missing or invalid type")
	}

	// Optional parameters - check if they exist, then validate type
	var repo string
	if repoValue, exists := parameters["repo"]; exists {
		if repoStr, ok := repoValue.(string); ok {
			repo = repoStr
			if err := validateRepoFormat(repo); err != nil {
				return manager.SearchCodeParams{}, err
			}
		} else {
			return manager.SearchCodeParams{}, fmt.Errorf("repo parameter invalid type")
		}
	}

	var language string
	if langValue, exists := parameters["language"]; exists {
		if langStr, ok := langValue.(string); ok {
			language = langStr
		} else {
			return manager.SearchCodeParams{}, fmt.Errorf("language parameter invalid type")
		}
	}

	var path string
	if pathValue, exists := parameters["path"]; exists {
		if pathStr, ok := pathValue.(string); ok {
			path = pathStr
		} else {
			return manager.SearchCodeParams{}, fmt.Errorf("path parameter invalid type")
		}
	}

	var limit int
	if limitValue, exists := parameters["limit"]; exists {
		if limitInt, ok := limitValue.(float64); ok { // JSON numbers come as float64
			limit = int(limitInt)
		} else {
			return manager.SearchCodeParams{}, fmt.Errorf("limit parameter invalid type")
		}
	}

	return manager.SearchCodeParams{
		Query:    query,
		Repo:     repo,
		Language: language,
		Path:     path,
		Limit:    limit,
	}, nil
}

func validateGitHubListParams(parameters map[string]interface{}) (manager.GitHubRepoIssuesParams, error) {
	repo, ok := parameters["repo"].(string)
	if !ok {
		return manager.GitHubRepoIssuesParams{}, fmt.Errorf("repo missing or invalid type")
	}

	if err := validateRepoFormat(repo); err != nil {
		return manager.GitHubRepoIssuesParams{}, err
	}

	var state string
	if stateValue, exists := parameters["state"]; exists {
		if stateStr, ok := stateValue.(string); ok {
			state = stateStr
		} else {
			return manager.GitHubRepoIssuesParams{}, fmt.Errorf("state parameter invalid type")
		}
	}

	var sort string
	if sortValue, exists := parameters["sort"]; exists {
		if sortStr, ok := sortValue.(string); ok {
			sort = sortStr
		} else {
			return manager.GitHubRepoIssuesParams{}, fmt.Errorf("sort parameter invalid type")
		}
	}

	var direction string
	if directionValue, exists := parameters["direction"]; exists {
		if directionStr, ok := directionValue.(string); ok {
			direction = directionStr
		} else {
			return manager.GitHubRepoIssuesParams{}, fmt.Errorf("direction parameter invalid type")
		}
	}

	var limit int
	if limitValue, exists := parameters["limit"]; exists {
		if limitInt, ok := limitValue.(float64); ok { // JSON numbers come as float64
			limit = int(limitInt)
		} else {
			return manager.GitHubRepoIssuesParams{}, fmt.Errorf("limit parameter invalid type")
		}
	}

	return manager.GitHubRepoIssuesParams{
		Repo:      repo,
		State:     state,
		Sort:      sort,
		Direction: direction,
		Limit:     limit,
	}, nil
}

func ValidateGitHubParams(toolName string, parameters map[string]interface{}) (manager.ToolParameter, error) {
	switch toolName {
	case "get-pull-requests":
		prParams, validateError := validateGitHubListParams(parameters)
		if validateError != nil {
			return manager.GitHubPullRequestParams{}, validateError
		}

		return prParams, nil
	case "get-repo-info":
		repoParams, validateError := validateRepoParams(parameters)
		if validateError != nil {
			return manager.GitHubRepoParams{}, validateError
		}

		return repoParams, nil
	case "get-recent-commits":
		repoParams, validateError := validateRepoParams(parameters)
		if validateError != nil {
			return manager.GitHubRepoParams{}, validateError
		}

		return repoParams, nil
	case "list-issues":
		repoIssuesParams, validateError := validateGitHubListParams(parameters)
		if validateError != nil {
			return manager.GitHubRepoIssuesParams{}, validateError
		}

		return repoIssuesParams, nil
	case "search-code":
		searchCodeParams, validateError := validateSearchCodeParams(parameters)
		if validateError != nil {
			return manager.SearchCodeParams{}, validateError
		}

		return searchCodeParams, nil
	default:
		return nil, fmt.Errorf("could not validate github params, tool %s does not exist", toolName)
	}
}
