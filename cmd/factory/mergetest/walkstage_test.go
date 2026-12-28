package mergetest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// stagedWalkFake is a fake claude that is both the walk's session, which
// claims T-1 and files an idea with the staged factory, and the filing
// session that staged factory starts, which commits an item on its own
// branch and pushes nothing, as sf-item's steps do (T-095).
const stagedWalkFake = `#!/bin/sh
prompt=$(cat)
result='{"session_id":"","total_cost_usd":0.1,"num_turns":1,"is_error":false,"result":"ok"}'
case $prompt in
"# sf-item"*)
	git worktree add -q --no-track -b docs/T-7-file ../filing origin/main
	cd ../filing
	printf -- '---\nid: T-7\ntitle: greet in French\nstatus: pending\nkind: feature\npriority: low\nacceptance: ["AC-1 greet --lang fr prints bonjour"]\n---\n' > docs/work-items/T-7.md
	git add -A && git commit -qm "docs(T-7): file work item"
	cd - > /dev/null
	git worktree remove ../filing
	echo "$result"
	exit ;;
esac
cd repo
../factory claim T-1 > "$WALK_OUT/claim" 2>&1
echo $? > "$WALK_OUT/claim.code"
../factory file "greet in French" > "$WALK_OUT/file" 2>&1
echo $? > "$WALK_OUT/file.code"
git -C ../origin.git branch --list 'feat/T-1-*' > "$WALK_OUT/branches"
echo walked > ../record.md
echo "$result"
`

// stagedSource writes into repo what this repository's make stage and make
// product-data need, as the working tree holds it, tests left out.
func stagedSource(t *testing.T, repo string) {
	t.Helper()
	const root = "../../.."
	out, err := exec.Command("git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--",
		"Makefile", "go.mod", "go.sum", "cmd", "internal", "steps", "skills", "agents", ".claude-plugin", "tools/stage").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		info, err := os.Lstat(filepath.Join(root, f))
		if err != nil || !info.Mode().IsRegular() || strings.HasSuffix(f, "_test.go") || strings.Contains(f, "/testdata/") {
			continue // deleted in the working tree, a link, or a test's
		}
		plugWrite(t, filepath.Join(repo, f), shipRead(t, filepath.Join(root, f)))
		if err := os.Chmod(filepath.Join(repo, f), info.Mode().Perm()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWalkOnThisRepositorysStage(t *testing.T) {
	t.Parallel()
	t.Run("T-095 AC-2: under a walk of make stage's roadmap seed, factory claim T-1 and factory file exit 0 and leave their branches on the stage's origin", func(t *testing.T) {
		repo := plugRepo(t)
		stagedSource(t, repo)
		plugWrite(t, filepath.Join(repo, ".claude/factory.yml"), "forge: none\njudges: []\nproduct: {dir: docs/product}\ncommands:\n  stage: make stage\n  product_data: make product-data\n")
		plugWrite(t, filepath.Join(repo, "docs/product/personas/session.md"), "---\nid: session\nname: A session\n---\n\nBuilds items.\n")
		plugWrite(t, filepath.Join(repo, "docs/product/journeys/J-01.md"), "---\nid: J-01\ntitle: Claim an item\npersonas: [session]\nseed: roadmap\nexpectations:\n  - \"E-1 [outcome] the origin holds a branch\"\n---\n\nClaim T-1.\n")
		plugGit(t, repo, "add", "-A")
		plugGit(t, repo, "commit", "-qm", "the product")
		plugGit(t, repo, "push", "-q", "origin", "main")

		fake, out := t.TempDir(), t.TempDir()
		if err := os.WriteFile(filepath.Join(fake, "claude"), []byte(stagedWalkFake), 0o755); err != nil {
			t.Fatal(err)
		}
		// The stage builds with this test's caches, not a new HOME's, and
		// without the flags of the make that runs the tests.
		env := plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()), "WALK_OUT="+out, "MAKEFLAGS=", "MFLAGS=")
		for _, k := range []string{"GOCACHE", "GOMODCACHE"} {
			v, err := exec.Command("go", "env", k).Output()
			if err != nil {
				t.Fatal(err)
			}
			env = append(env, k+"="+strings.TrimSpace(string(v)))
		}
		stdout, stderr, err := plugRun(t, plugBuild(t), env, "--repo", repo, "--offline", "walk", "J-01", "session")
		if err != nil {
			t.Fatalf("walk: %v\n%s", err, stderr)
		}
		for _, c := range []string{"claim", "file"} {
			if code := strings.TrimSpace(shipRead(t, filepath.Join(out, c+".code"))); code != "0" {
				t.Errorf("the staged factory %s exited %s:\n%s", c, code, shipRead(t, filepath.Join(out, c)))
			}
		}
		if b := strings.Fields(shipRead(t, filepath.Join(out, "branches"))); len(b) != 1 || !strings.HasPrefix(b[0], "feat/T-1-") {
			t.Errorf("the stage's origin lists %q for feat/T-1-*, want one branch", b)
		}
		// What the study reads: the data make product-data took after the walk.
		paths := strings.Fields(stdout)
		if len(paths) != 2 {
			t.Fatalf("walk printed %q", stdout)
		}
		data, err := exec.Command("git", "-C", repo, "show", "origin/docs/study-"+strings.Split(paths[0], "/")[3]+":"+paths[1]).Output()
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"refs/heads/feat/T-1-", "refs/heads/docs/T-7-file"} {
			if !strings.Contains(string(data), want) {
				t.Errorf("the walk's data names no %s:\n%s", want, data)
			}
		}
	})
}
