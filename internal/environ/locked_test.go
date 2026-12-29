package environ

import (
	"fmt"
	"math/rand"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/quick"
)

// lockedInput is an environment drawn from credentials, git config
// entries (numbered from 0, as git reads them), the lock's own variables
// and plain ones, in any order.
type lockedInput struct{ env []string }

func (lockedInput) Generate(r *rand.Rand, size int) reflect.Value {
	var env []string
	n := r.Intn(4)
	for i := 0; i < n; i++ {
		key := fmt.Sprintf("k%d.v", i)
		if r.Intn(3) == 0 {
			key = []string{"remote.origin.pushurl", "Remote.origin.pushURL"}[r.Intn(2)] // a lock around this one
		}
		env = append(env, fmt.Sprintf("GIT_CONFIG_KEY_%d=%s", i, key), fmt.Sprintf("GIT_CONFIG_VALUE_%d=%d", i, r.Int()))
	}
	if n > 0 || r.Intn(2) == 0 {
		env = append(env, "GIT_CONFIG_COUNT="+strconv.Itoa(n))
	}
	pool := append(slices.Clone(CredentialVars), "GIT_TERMINAL_PROMPT", "GH_CONFIG_DIR", "GIT_CONFIG_PARAMETERS", "PATH", "HOME", "A", "B_C")
	for i := r.Intn(size + 1); i > 0; i-- {
		env = append(env, pool[r.Intn(len(pool))]+"="+strconv.Itoa(r.Int()))
	}
	r.Shuffle(len(env), func(i, j int) { env[i], env[j] = env[j], env[i] })
	return reflect.ValueOf(lockedInput{env})
}

func TestLocked(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	push := ""
	prop := func(in lockedInput) bool {
		out, err := Locked(in.env, dir, push)
		if err != nil {
			t.Log(err)
			return false
		}
		var keys, plain, wantPlain []string
		// A nil env is the process's environment, as Locked reads it (Of):
		// the generator draws one about once in 400 inputs.
		for _, kv := range Of(in.env) {
			k, _, _ := strings.Cut(kv, "=")
			if !slices.Contains(CredentialVars, k) && !strings.HasPrefix(k, "GIT_") && k != "GH_CONFIG_DIR" {
				wantPlain = append(wantPlain, kv)
			}
		}
		for _, kv := range out {
			k, _, _ := strings.Cut(kv, "=")
			switch {
			case slices.Contains(CredentialVars, k), k == "GIT_CONFIG_PARAMETERS":
				t.Logf("%s reached the locked environment", k)
				return false
			case strings.HasPrefix(k, "GIT_CONFIG_KEY_"):
				keys = append(keys, Get(out, k))
			case strings.HasPrefix(k, "GIT_"), k == "GH_CONFIG_DIR":
			default:
				plain = append(plain, kv)
			}
		}
		n := len(keys)
		wantPush := push
		if push == "" {
			wantPush = filepath.Join(dir, "no-push", "nowhere.git")
		}
		for _, k := range keys[:max(n-2, 0)] {
			if strings.EqualFold(k, "remote.origin.pushurl") {
				t.Logf("an inherited push URL is kept beside the lock's: %s", k)
				return false
			}
		}
		return slices.Equal(plain, wantPlain) &&
			Get(out, "GIT_CONFIG_COUNT") == strconv.Itoa(n) && n >= 2 &&
			keys[n-2] == "remote.origin.pushurl" && keys[n-1] == "credential.helper" &&
			Get(out, "GIT_CONFIG_VALUE_"+strconv.Itoa(n-2)) == wantPush &&
			Get(out, "GIT_CONFIG_VALUE_"+strconv.Itoa(n-1)) == "" &&
			Get(out, "GIT_TERMINAL_PROMPT") == "0" &&
			Get(out, "GH_CONFIG_DIR") == filepath.Join(dir, "no-gh-config")
	}
	t.Run("the locked environment holds no credential, every plain variable in order, and the push lock last whatever came in", func(t *testing.T) {
		if err := quick.Check(prop, nil); err != nil {
			t.Error(err)
		}
	})
	t.Run("the property holds with a push URL given, a walk's stage's origin (T-095)", func(t *testing.T) {
		push = filepath.Join(dir, "stage", "origin.git")
		defer func() { push = "" }()
		if err := quick.Check(prop, nil); err != nil {
			t.Error(err)
		}
	})
	t.Run("T-142 AC-1: the property holds on a nil environment, read as the process's own", func(t *testing.T) {
		if !prop(lockedInput{env: nil}) {
			t.Error("the property failed on lockedInput{env: nil}")
		}
	})
	t.Run("the operator's own git config entries are kept, renumbered, before the lock's", func(t *testing.T) {
		out, err := Locked([]string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=core.x", "GIT_CONFIG_VALUE_0=y", "GIT_CONFIG_PARAMETERS='credential.helper'='osxkeychain'", "GH_TOKEN=s"}, dir, "")
		if err != nil {
			t.Fatal(err)
		}
		if Get(out, "GIT_CONFIG_KEY_0") != "core.x" || Get(out, "GIT_CONFIG_VALUE_0") != "y" || Get(out, "GIT_CONFIG_KEY_1") != "remote.origin.pushurl" || Get(out, "GIT_CONFIG_COUNT") != "3" {
			t.Errorf("Locked gave %q", out)
		}
		if Get(out, "GIT_CONFIG_PARAMETERS") != "" || Get(out, "GH_TOKEN") != "" {
			t.Errorf("a credential or GIT_CONFIG_PARAMETERS passed: %q", out)
		}
	})
}
