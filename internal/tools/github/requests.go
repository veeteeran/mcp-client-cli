package github

import (
	"github.com/viet/mcp-client-cli/internal/request"
	"github.com/viet/mcp-client-cli/internal/tools"
)

func NewRepoInfoRequest(repo string) request.DaemonRequest {
	req := tools.NewToolRequestBase("github", "get-repo-info")
	req.Parameters["repo"] = repo
	return req
}

func NewRecentCommitsRequest(repo string) request.DaemonRequest {
	req := tools.NewToolRequestBase("github", "get-recent-commits")
	req.Parameters["repo"] = repo
	return req
}

func NewSearchCodeRequest(query, repo, language, path string, limit int) request.DaemonRequest {
	req := tools.NewToolRequestBase("github", "search-code")
	req.Parameters["query"] = query
	req.Parameters["repo"] = repo
	req.Parameters["language"] = language
	req.Parameters["path"] = path
	req.Parameters["limit"] = limit
	return req
}

func NewPRRequest(repo, state, sort, direction string, limit int) request.DaemonRequest {
	req := tools.NewToolRequestBase("github", "get-pull-requests")
	req.Parameters["repo"] = repo
	req.Parameters["state"] = state
	req.Parameters["sort"] = sort
	req.Parameters["direction"] = direction
	req.Parameters["limit"] = limit
	return req
}

func NewRepoIssuesRequest(repo, state, sort, direction string, limit int) request.DaemonRequest {
	req := tools.NewToolRequestBase("github", "list-issues")
	req.Parameters["repo"] = repo
	req.Parameters["state"] = state
	req.Parameters["sort"] = sort
	req.Parameters["direction"] = direction
	req.Parameters["limit"] = limit
	return req
}
