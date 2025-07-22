package weather

import (
	"github.com/viet/mcp-client-cli/internal/request"
	"github.com/viet/mcp-client-cli/internal/tools"
)

func NewForecastRequest(latitude, longitude float64) request.DaemonRequest {
	req := tools.NewToolRequestBase("weather", "get-forecast")
	req.Parameters["latitude"] = latitude
	req.Parameters["longitude"] = longitude
	return req
}

func NewWeatherAlertRequest(state string) request.DaemonRequest {
	req := tools.NewToolRequestBase("weather", "get-alerts")
	req.Parameters["state"] = state
	return req
}
