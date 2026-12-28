package environ

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// CredentialVars are left out of a locked environment (T-041, D-096).
var CredentialVars = []string{"GH_TOKEN", "GITHUB_TOKEN", "GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN", "SSH_AUTH_SOCK", "GIT_ASKPASS", "SSH_ASKPASS"}

// pushKey is the config entry the lock sets for origin's pushes.
const pushKey = "remote.origin.pushurl"

// Locked is env (the process's when nil) without the forge and SSH
// credentials, with gh pointed at an empty config (made under dir), no
// terminal prompt, and git told, after env's own GIT_CONFIG_COUNT entries,
// that origin pushes to push (empty: a path under dir that does not exist)
// and that no credential helper answers. push is only ever a throwaway
// repository on disk: a walk's stage (T-095). A runner session starts with it (D-096), and
// so do the commands the gate and the evidence run from a branch (BUG-033).
// GIT_CONFIG_PARAMETERS, which git reads after the COUNT entries, is left
// out too. It checks nothing (D-001).
func Locked(env []string, dir, push string) ([]string, error) {
	ghDir := filepath.Join(dir, "no-gh-config")
	if err := os.MkdirAll(ghDir, 0o700); err != nil {
		return nil, err
	}
	if push == "" {
		push = filepath.Join(dir, "no-push", "nowhere.git")
	}
	ours := [][2]string{{pushKey, push}, {"credential.helper", ""}}
	var out []string
	theirs := map[string]string{}
	n := 0
	for _, kv := range Of(env) {
		k, v, _ := strings.Cut(kv, "=")
		switch {
		case slices.Contains(CredentialVars, k), k == "GIT_TERMINAL_PROMPT", k == "GH_CONFIG_DIR",
			k == "GIT_CONFIG_PARAMETERS": // git applies it after the COUNT entries, so it could undo ours
			continue
		case k == "GIT_CONFIG_COUNT":
			n, _ = strconv.Atoi(v)
			continue
		case strings.HasPrefix(k, "GIT_CONFIG_KEY_"), strings.HasPrefix(k, "GIT_CONFIG_VALUE_"):
			theirs[k] = v
			continue
		}
		out = append(out, kv)
	}
	// env's entries first, renumbered; ours last, so they win. git pushes to
	// every push URL it is given, so one of env's (a lock this one is
	// inside) is replaced, not joined.
	var all [][2]string
	for i := 0; i < n; i++ {
		key, ok := theirs["GIT_CONFIG_KEY_"+strconv.Itoa(i)]
		if !ok {
			break
		}
		if strings.EqualFold(key, pushKey) {
			continue
		}
		all = append(all, [2]string{key, theirs["GIT_CONFIG_VALUE_"+strconv.Itoa(i)]})
	}
	all = append(all, ours...)
	for i, kv := range all {
		out = append(out, fmt.Sprintf("GIT_CONFIG_KEY_%d=%s", i, kv[0]), fmt.Sprintf("GIT_CONFIG_VALUE_%d=%s", i, kv[1]))
	}
	return append(out, "GIT_CONFIG_COUNT="+strconv.Itoa(len(all)), "GIT_TERMINAL_PROMPT=0", "GH_CONFIG_DIR="+ghDir), nil
}
