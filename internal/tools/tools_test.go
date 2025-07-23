package tools

import (
	"reflect"
	"testing"

	"github.com/viet/mcp-client-cli/internal/request"
)

func TestNewToolRequestBase(t *testing.T) {
	got := NewToolRequestBase("testServer", "testTool")
	want := request.DaemonRequest{
		Command:    "tool",
		Name:       "testServer",
		Tool:       "testTool",
		Parameters: make(map[string]interface{}),
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, wanted %+v", got, want)
	}
}
