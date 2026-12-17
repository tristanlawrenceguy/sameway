package llm_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/llm"
)

// The program's MCP server is told the tab the person is looking at, so
// the tools it runs work there; from Home nothing is added.
func TestACommandProviderTellsItsToolsTheTab(t *testing.T) {
	c := &llm.Command{
		Template:   os.Args[0] + " -test.run=TestHelperCLI -- --model {model} --mcp-config {mcp} --output-format json",
		Field:      "result",
		Workspace:  t.TempDir(),
		Executable: "/bin/sameway",
	}
	os.Setenv("SAMEWAY_FAKE_CLI", "1")
	defer os.Unsetenv("SAMEWAY_FAKE_CLI")
	msgs := []llm.Message{{Role: llm.RoleUser, Content: "add it here"}}
	resp, err := c.Complete(context.Background(), llm.Request{Messages: msgs, On: "tab1"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp.Text, `"mcp","--assistant","--on","tab1"]`) {
		t.Errorf("the MCP server is started on the tab: %s", resp.Text)
	}
	resp, err = c.Complete(context.Background(), llm.Request{Messages: msgs})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(resp.Text, "--on") {
		t.Errorf("from Home no tab is named: %s", resp.Text)
	}
}
