package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/examples"
	"github.com/tristanlawrenceguy/sameway/internal/workspace"
)

// A workspace made on a phone starts with no model, said plainly: the
// starter's guess at Ollama on this computer met a person on a phone as
// an address that "isn't answering", where there is nothing to answer.
// It sets what the program was built for, so it does not run alongside
// the others, and puts it back.
func TestAWorkspaceMadeOnAPhoneStartsWithNoModel(t *testing.T) {
	was := onPhone
	onPhone = true
	defer func() { onPhone = was }()

	dir := t.TempDir()
	if err := workspace.Init(dir, examples.FS, examples.StarterRoot, false); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(dir, workspace.ConfigFile)
	found, signedIn, err := firstModel(config, true)
	if err != nil || found != nil || signedIn != "" {
		t.Fatalf("firstModel on a phone = %v, %q, %v; want nothing found", found, signedIn, err)
	}
	raw, _ := os.ReadFile(config)
	if !strings.Contains(string(raw), "provider: none") || strings.Contains(string(raw), "provider: openai") {
		t.Errorf("the workspace should say it has no model:\n%s", raw)
	}
}
