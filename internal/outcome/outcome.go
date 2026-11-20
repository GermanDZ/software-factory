// Package outcome reports what happened to each item after its pull request
// opened: the hours to its merge, the commits added after it opened, and
// the fix commits that name it after the merge (T-019, D-025). It is derived
// on every read from the base's log and one forge call; nothing is stored.
package outcome

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/GermanDZ/software-factory/internal/environ"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/state"
)

// Note is what the report says under its rows: the convention it counts by
// misses a fix whose subject forgets the id.
const Note = "reworked counts only fix commits that name the item: a floor."

// PR is a merged pull request, in the shape GitHub's fields have.
type PR struct {
	Number      int       `json:"number"`
	URL         string    `json:"url"`
	CreatedAt   time.Time `json:"createdAt"`
	MergedAt    time.Time `json:"mergedAt"`
	MergeCommit struct {
		OID string `json:"oid"`
	} `json:"mergeCommit"`
	HeadRefOid string `json:"headRefOid"`
	Commits    []struct {
		CommittedDate time.Time `json:"committedDate"`
	} `json:"commits"`
}

// Forge lists the repository's merged pull requests; nil means none is read
// (offline, or forge: none).
type Forge func() ([]PR, error)

// prQuery asks for every merged pull request, 100 a page, with up to 100
// commits each and no commit authors: `gh pr list --json commits` asks for
// authors too, and GitHub refuses that query from 50 pull requests on
// (gotchas.md).
const prQuery = `query($owner: String!, $name: String!, $endCursor: String) {
  repository(owner: $owner, name: $name) {
    pullRequests(states: MERGED, first: 100, after: $endCursor) {
      pageInfo { hasNextPage endCursor }
      nodes { number url createdAt mergedAt mergeCommit { oid } headRefOid
        commits(first: 100) { nodes { commit { committedDate } } } }
    }
  }
}`

// prJQ prints each pull request as one JSON object in PR's shape.
const prJQ = `.data.repository.pullRequests.nodes[] | {number, url, createdAt, mergedAt, mergeCommit, headRefOid, commits: [.commits.nodes[].commit]}`

// GitHub lists the repository's merged pull requests with one paginated
// gh api graphql call, run with env as its environment (nil: the
// process's; T-064).
func GitHub(root string, env []string) Forge {
	return func() ([]PR, error) {
		cmd := environ.Command(env, "gh", "api", "graphql", "--paginate",
			"-F", "owner={owner}", "-F", "name={repo}", "-f", "query="+prQuery, "--jq", prJQ)
		cmd.Dir = root
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("gh api graphql: %w: %s", err, strings.TrimSpace(stderr.String()))
		}
		return decodePRs(out)
	}
}

// decodePRs reads a stream of PR objects, one per pull request.
func decodePRs(b []byte) ([]PR, error) {
	var prs []PR
	dec := json.NewDecoder(bytes.NewReader(b))
	for dec.More() {
		var pr PR
		if err := dec.Decode(&pr); err != nil {
			return nil, fmt.Errorf("gh api graphql: %w", err)
		}
		prs = append(prs, pr)
	}
	return prs, nil
}

// Fix is a commit on the base that reworks an item.
type Fix struct {
	SHA     string `json:"sha"`
	Subject string `json:"subject"`
}

// Row is one item the base holds as done.
type Row struct {
	ID string `json:"id"`
	// Merge is the first first-parent commit of the base at which the
	// item's file reads status: done.
	Merge     string    `json:"merge"`
	MergeTime time.Time `json:"merge_time"`
	// PR, Hours and After are nil when no pull request was read for it.
	PR    *int     `json:"pr"`
	URL   string   `json:"url,omitempty"`
	Hours *float64 `json:"hours"`
	After *int     `json:"commits_after_opening"`
	// Reworked are the fix commits after Merge that name the item, oldest
	// first; empty when none.
	Reworked []Fix `json:"reworked"`
	// TestsPassed: the item's tests verdict at Merge reads pass, current
	// at the merged head or not (D-025 §5).
	TestsPassed bool `json:"tests_passed"`
}

// Count is n of so many rows.
type Count struct {
	N  int `json:"n"`
	Of int `json:"of"`
}

// Split is a count over all rows, and over those the tests judge passed
// and those it did not.
type Split struct {
	All         Count `json:"all"`
	TestsPassed Count `json:"tests_passed"`
	NotPassed   Count `json:"not_passed"`
}

func (s *Split) add(passed, hit bool) {
	part := &s.NotPassed
	if passed {
		part = &s.TestsPassed
	}
	for _, c := range []*Count{&s.All, part} {
		c.Of++
		if hit {
			c.N++
		}
	}
}

// Totals are the measures over the rows (D-019 §3). MergedAsOpened counts
// rows with a pull request and no commit after it opened, over rows with a
// pull request; nil when no row has one (offline). Reworked counts rows
// with a fix after the merge, over all rows.
type Totals struct {
	MergedAsOpened *Split `json:"merged_as_opened"`
	Reworked       Split  `json:"reworked"`
}

// Sum is the totals of rows.
func Sum(rows []Row) Totals {
	var t Totals
	var mao Split
	for _, r := range rows {
		if r.PR != nil && r.After != nil {
			mao.add(r.TestsPassed, *r.After == 0)
		}
		t.Reworked.add(r.TestsPassed, len(r.Reworked) > 0)
	}
	if mao.All.Of > 0 {
		t.MergedAsOpened = &mao
	}
	return t
}

var fixTypeRe = regexp.MustCompile(`^fix(\([^)]*\))?!?:`)

// Reworks says whether a commit subject is of type fix and names id as a
// whole segment: T-1 is not named by T-15 nor by ST-1.
func Reworks(subject, id string) bool {
	if !fixTypeRe.MatchString(subject) {
		return false
	}
	return regexp.MustCompile(`(^|[^A-Za-z0-9])` + regexp.QuoteMeta(id) + `([^A-Za-z0-9]|$)`).MatchString(subject)
}

// Rows is a row per item the base holds as done, ordered by its merge's
// committer date, then id. merged are the forge's merged pull requests;
// with none, each row's PR, Hours and After stay nil.
func Rows(e *state.Engine, merged []PR) ([]Row, error) {
	base, dir := e.Adapter.Base, e.Adapter.ItemsDir
	byMerge := make(map[string]*PR, len(merged))
	for i := range merged {
		if oid := merged[i].MergeCommit.OID; oid != "" {
			byMerge[oid] = &merged[i]
		}
	}
	rows := []Row{}
	for id, it := range e.BaseItems {
		if it.Status != "done" {
			continue
		}
		m, when, err := doneAt(e, base, dir+"/"+id+".md")
		if err != nil {
			return nil, err
		}
		if m == "" {
			continue
		}
		r := Row{ID: id, Merge: m, MergeTime: when, Reworked: []Fix{}}
		if len(byMerge) > 0 {
			pr, err := prFor(e.Root, base, m, byMerge)
			if err != nil {
				return nil, err
			}
			if pr != nil {
				n, h, after := pr.Number, round1(pr.MergedAt.Sub(pr.CreatedAt).Hours()), 0
				for _, c := range pr.Commits {
					if c.CommittedDate.After(pr.CreatedAt) {
						after++
					}
				}
				r.PR, r.URL, r.Hours, r.After = &n, pr.URL, &h, &after
			}
		}
		if r.Reworked, err = reworked(e.Root, base, m, id); err != nil {
			return nil, err
		}
		// At the merge, whose tree is the merged branch's, so it is read
		// offline too; a broken file counts as none, as Verdict says.
		r.TestsPassed = testsPassed(e, m, id)
		rows = append(rows, r)
	}
	sort.Slice(rows, func(i, j int) bool {
		if !rows[i].MergeTime.Equal(rows[j].MergeTime) {
			return rows[i].MergeTime.Before(rows[j].MergeTime)
		}
		return rows[i].ID < rows[j].ID
	})
	return rows, nil
}

// testsPassed says whether id's tests verdict at ref reads pass, current
// at the merged head or not (D-025 §5).
func testsPassed(e *state.Engine, ref, id string) bool {
	v, ok := e.Verdict(ref, id, "tests")
	return ok && strings.ToLower(strings.TrimSpace(v.Verdict)) == "pass"
}

// doneAt is the first first-parent commit of base whose path reads
// status: done, and its committer time; "" when none does. On a merge
// commit, --first-parent diffs against the first parent, so the merge, not
// the branch's own done commit, is the one listed.
func doneAt(e *state.Engine, base, path string) (string, time.Time, error) {
	out, err := git(e.Root, "log", "--first-parent", "--reverse", "--format=%H %ct", base, "--", path)
	if err != nil {
		return "", time.Time{}, err
	}
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		f := strings.Fields(l)
		if len(f) != 2 {
			continue
		}
		b, ok := e.Show(f[0], path)
		if !ok {
			continue
		}
		it, err := items.Parse(b)
		if err != nil || it.Status != "done" {
			continue
		}
		sec, err := strconv.ParseInt(f[1], 10, 64)
		if err != nil {
			return "", time.Time{}, err
		}
		return f[0], time.Unix(sec, 0).UTC(), nil
	}
	return "", time.Time{}, nil
}

// prFor is the pull request whose merge commit is m, or else the first
// first-parent commit after m that is one (a rebase merge, where the done
// commit precedes the last rebased commit).
func prFor(root, base, m string, byMerge map[string]*PR) (*PR, error) {
	if pr := byMerge[m]; pr != nil {
		return pr, nil
	}
	out, err := git(root, "rev-list", "--first-parent", "--reverse", m+".."+base)
	if err != nil {
		return nil, err
	}
	for _, c := range strings.Fields(out) {
		if pr := byMerge[c]; pr != nil {
			return pr, nil
		}
	}
	return nil, nil
}

// reworked are the commits in m..base that rework id, oldest first.
func reworked(root, base, m, id string) ([]Fix, error) {
	out, err := git(root, "log", "--reverse", "--format=%H%x00%s", m+".."+base)
	if err != nil {
		return nil, err
	}
	fixes := []Fix{}
	for _, l := range strings.Split(out, "\n") {
		sha, subject, ok := strings.Cut(l, "\x00")
		if ok && Reworks(subject, id) {
			fixes = append(fixes, Fix{SHA: sha, Subject: subject})
		}
	}
	return fixes, nil
}

func round1(h float64) float64 {
	v, _ := strconv.ParseFloat(strconv.FormatFloat(h, 'f', 1, 64), 64)
	return v
}

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}
