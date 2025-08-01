package github

import (
	"fmt"
	"slices"
	"strings"
)

func validateRepoParams(parameters map[string]interface{}) error {
	repo, ok := parameters["repo"].(string)
	if !ok {
		return fmt.Errorf("expected repo parameter to be type string but received %T", parameters["repo"])
	}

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

func validateLimitParam(parameters map[string]interface{}) error {
	if limitValue, exists := parameters["limit"]; exists {
		limitFloat, ok := limitValue.(float64)
		if !ok {
			return fmt.Errorf("expected limit parameter to be type int but received %T", limitValue)
		}

		limitInt := int(limitFloat)
		if limitInt < 1 || limitInt > 100 {
			return fmt.Errorf("limit parameter minimum is 1 and maximum is 100 but received %d", limitInt)
		}
	}

	return nil
}

func validateStateParam(parameters map[string]interface{}) error {
	if stateValue, exists := parameters["state"]; exists {
		stateStr, ok := stateValue.(string)
		if !ok {
			return fmt.Errorf("expected state parameter to be type string but received type %T", stateValue)
		}
		validState := []string{"open", "closed", "all"}

		if !slices.Contains(validState, stateStr) {
			return fmt.Errorf("state parameter can be 'open', 'closed', or 'all' but received %s", stateStr)
		}
	}

	return nil
}

func validateSortParam(parameters map[string]interface{}) error {
	if sortValue, exists := parameters["sort"]; exists {
		sortStr, ok := sortValue.(string)
		if !ok {
			return fmt.Errorf("expected sort parameter to be type string but received type %T", sortValue)
		}
		validSort := []string{"created", "updated", "comments"}

		if !slices.Contains(validSort, sortStr) {
			return fmt.Errorf("sort parameter can be 'created', 'updated', or 'comments' but received %s", sortStr)
		}
	}

	return nil
}

func validateDirectionParam(parameters map[string]interface{}) error {
	if directionValue, exists := parameters["direction"]; exists {
		directionStr, ok := directionValue.(string)
		if !ok {
			return fmt.Errorf("expected direction parameter to be type string but received type %T", directionValue)
		}
		validDirection := []string{"asc", "desc"}

		if !slices.Contains(validDirection, directionStr) {
			return fmt.Errorf("direction parameter can be 'asc' or 'desc' but received %s", directionStr)
		}
	}

	return nil
}

func validateSearchCodeDomain(parameters map[string]interface{}) error {
	if _, exists := parameters["repo"]; exists {
		if err := validateRepoParams(parameters); err != nil {
			return err
		}
	}

	if limitParamErr := validateLimitParam(parameters); limitParamErr != nil {
		return limitParamErr
	}

	return nil
}

func validateGitHubListDomain(parameters map[string]interface{}) error {
	if repoParamErr := validateRepoParams(parameters); repoParamErr != nil {
		return repoParamErr
	}

	if limitParamErr := validateLimitParam(parameters); limitParamErr != nil {
		return limitParamErr
	}

	if stateParamErr := validateStateParam(parameters); stateParamErr != nil {
		return stateParamErr
	}

	if sortParamErr := validateSortParam(parameters); sortParamErr != nil {
		return sortParamErr
	}

	if directionParamErr := validateDirectionParam(parameters); directionParamErr != nil {
		return directionParamErr
	}

	return nil
}

func validateRecentCommitsDomain(parameters map[string]interface{}) error {
	if repoParamError := validateRepoParams(parameters); repoParamError != nil {
		return repoParamError
	}

	if limitParamError := validateLimitParam(parameters); limitParamError != nil {
		return limitParamError
	}

	return nil
}

func ValidateGitHubDomain(toolName string, parameters map[string]interface{}) error {
	switch toolName {
	case "get-pull-requests":
		validateError := validateGitHubListDomain(parameters)
		if validateError != nil {
			return validateError
		}

		return nil
	case "get-repo-info":
		validateError := validateRepoParams(parameters)
		if validateError != nil {
			return validateError
		}

		return nil
	case "get-recent-commits":
		if validateError := validateRecentCommitsDomain(parameters); validateError != nil {
			return validateError
		}

		return nil
	case "list-issues":
		validateError := validateGitHubListDomain(parameters)
		if validateError != nil {
			return validateError
		}

		return nil
	case "search-code":
		validateError := validateSearchCodeDomain(parameters)
		if validateError != nil {
			return validateError
		}

		return nil
	default:
		return fmt.Errorf("could not validate github params, tool %s does not exist", toolName)
	}
}
