package sessiontest

import (
	"context"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

func TestInProcessPluginHome(t *testing.T) {
	t.Parallel()
	t.Run("T-064 AC-1: an in-process session command looks for the installed plugin under the HOME it was given, not the test process's", func(t *testing.T) {
		repo := plugRepo(t)
		home := t.TempDir()
		env := []string{"HOME=" + home, "FACTORY_PLUGIN_DIR=", "CLAUDE_CONFIG_DIR=", "CLAUDE_CODE_PLUGIN_CACHE_DIR="}
		_, stderr, code := factorytest.Run(context.Background(), t.TempDir(), env, "--repo", repo, "--offline", "file", "an idea")
		if code != 1 || !strings.Contains(stderr, "no software-factory plugin found") || !strings.Contains(stderr, home+"/.claude/plugins/installed_plugins.json") {
			t.Errorf("file exited %d; want 1 and a message naming %s's install record:\n%s", code, home, stderr)
		}
	})
}
