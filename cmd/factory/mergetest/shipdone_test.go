package mergetest

import (
	"strings"
	"testing"
)

// shipDoneBrief is factory brief T-1's step and its "What good looks like",
// for a T-1 at verified (next sf-ship) under the given adapter lines, read
// offline so the forge is not asked for a pull request.
func shipDoneBrief(t *testing.T, lines string) (step, good string) {
	t.Helper()
	w, _, _ := shipPRRepoFiles(t, "true", lines, nil, nil)
	if out, errs, code := shipRun(t, w, nil, "--offline", "--json", "state", "T-1"); code != 0 || !strings.Contains(out, `"verified"`) || !strings.Contains(out, `"sf-ship"`) {
		t.Fatalf("T-1 does not read verified, next sf-ship (exit %d):\n%s%s", code, out, errs)
	}
	out, errs, code := shipRun(t, w, nil, "--offline", "brief", "T-1")
	if code != 0 {
		t.Fatalf("factory brief T-1 exited %d:\n%s%s", code, out, errs)
	}
	flat := strings.Join(strings.Fields(out), " ")
	s := strings.Index(flat, "## The step ")
	g := strings.Index(flat, "## What good looks like ")
	if s < 0 || g < s {
		t.Fatalf("the brief has no step and judgment sections:\n%s", out)
	}
	good = flat[g:]
	if r := strings.Index(good, "## Read first"); r > 0 {
		good = good[:r]
	}
	if c := strings.Index(good, "## Commands"); c > 0 {
		good = good[:c]
	}
	return flat[s:g], good
}

// The adapters a ship runs under: merge self or owner, with a forge or none.
var shipDoneAdapters = map[string]string{
	"self, github":  "forge: github\nmerge: self\n",
	"self, none":    "forge: none\nmerge: self\n",
	"owner, github": "forge: github\nmerge: owner\n",
	"owner, none":   "forge: none\nmerge: owner\n",
}

// The wording AC-1 adds under merge self, and AC-2's under every adapter.
const (
	shipDoneMergeRule = "Never merge, or fast-forward the base, while `docs/work-items/T-1.md` on the branch does not read `status: done`"
	shipDoneBeforePR  = "Run `factory done T-1` before `factory pr T-1` and before any merge"
	shipDoneNeeds     = "done needs every criterion not marked `[tried]` to be met"
	shipDoneTriedOpen = "an open `[tried]` criterion ships open (D-085)"
	shipDoneFixed     = "A criterion other than `[tried]` that is not met is fixed in this session"
	shipDoneCannot    = "If it cannot be, don't run `factory done T-1`, don't merge or fast-forward the base, and write the reason under `## Not checked` in `docs/work-items/T-1/ship-notes.md`"
	shipDoneNoForge   = "don't run `factory pr T-1` (it would record the item as shipped): commit ship-notes.md and push the branch with `git push origin HEAD`, unmerged; the item still reads `verified`, so `factory run` resumes the session and then logs it stuck"
	shipDoneStillPR   = "still run `factory pr T-1`, so the pull request stays open, unmerged, with that reason in its body"
)

func TestTheShipMergesOnlyADoneItem(t *testing.T) {
	t.Parallel()
	t.Run("BUG-019 AC-1: under merge self, with a forge or none, the ship brief for a verified item runs factory done before factory pr and any merge, and never merges an item whose file does not read status done", func(t *testing.T) {
		for _, name := range []string{"self, github", "self, none"} {
			step, _ := shipDoneBrief(t, shipDoneAdapters[name])
			for _, want := range []string{shipDoneBeforePR, shipDoneMergeRule} {
				if !strings.Contains(step, want) {
					t.Errorf("the step lacks %q:\n%s", want, step)
				}
			}
			done, pr := strings.Index(step, "Run `factory done T-1`"), strings.Index(step, "Run `factory pr T-1`")
			if done < 0 || pr < 0 || done > pr {
				t.Errorf("the step does not run factory done (at %d) before factory pr (at %d):\n%s", done, pr, step)
			}
			merge := strings.Index(step, "fast-forward of the base")
			if name == "self, github" {
				merge = strings.Index(step, "gh pr merge")
			}
			if merge < 0 || merge < done {
				t.Errorf("the step merges (at %d) before it runs factory done (at %d):\n%s", merge, done, step)
			}
		}
	})

	t.Run("BUG-019 AC-2: under every adapter the ship brief for a verified item says done needs every criterion not marked tried to be met and an open tried criterion ships open, in its step and in What good looks like", func(t *testing.T) {
		for _, name := range []string{"self, github", "self, none", "owner, github", "owner, none"} {
			step, good := shipDoneBrief(t, shipDoneAdapters[name])
			for _, gone := range []string{"done only when every criterion is met", "If the item is finished"} {
				if strings.Contains(step+good, gone) {
					t.Errorf("the brief still says %q", gone)
				}
			}
			for part, text := range map[string]string{"step": step, "What good looks like": good} {
				for _, want := range []string{shipDoneNeeds, shipDoneTriedOpen} {
					if !strings.Contains(text, want) {
						t.Errorf("the %s lacks %q:\n%s", part, want, text)
					}
				}
			}
		}
	})

	t.Run("BUG-019 AC-3: under merge owner, with a forge or none, the ship brief holds none of the merge self status done rule and still holds the tried wording", func(t *testing.T) {
		for _, name := range []string{"owner, github", "owner, none"} {
			step, good := shipDoneBrief(t, shipDoneAdapters[name])
			for _, gone := range []string{shipDoneMergeRule, "`status: done`", shipDoneBeforePR, shipDoneCannot, shipDoneStillPR, "merge: self"} {
				if strings.Contains(step+good, gone) {
					t.Errorf("under merge owner the brief holds %q:\n%s", gone, step)
				}
			}
			if !strings.Contains(step, shipDoneNeeds) || !strings.Contains(step, shipDoneTriedOpen) {
				t.Errorf("under merge owner the step lacks the tried wording:\n%s", step)
			}
		}
	})

	t.Run("BUG-019 AC-4: under merge self, with a forge or none, the ship brief fixes an unmet criterion in the session, or leaves the item unmerged and not done with the reason under Not checked", func(t *testing.T) {
		for _, name := range []string{"self, github", "self, none"} {
			step, _ := shipDoneBrief(t, shipDoneAdapters[name])
			for _, want := range []string{shipDoneFixed, shipDoneCannot} {
				if !strings.Contains(step, want) {
					t.Errorf("the step lacks %q:\n%s", want, step)
				}
			}
			if got := strings.Contains(step, shipDoneStillPR); got != (name == "self, github") {
				t.Errorf("with %s, the step says the pull request stays open: %v, want %v:\n%s", name, got, name == "self, github", step)
			}
			if name == "self, none" && !strings.Contains(step, shipDoneNoForge) {
				t.Errorf("with no forge, the step lacks %q:\n%s", shipDoneNoForge, step)
			}
		}
	})
}
