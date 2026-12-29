// Package outcome reports what happened to each item after its pull request
// opened: the hours to its merge, the commits added after it opened, and
// the fix commits that name it after the merge (T-019, D-025). It is derived
// on every read from the base's log and one forge call; nothing is stored.
//
// Beside those rows it reads, from the base alone, how each merge was
// verified (Merges, T-049), what became of each study report's findings
// (Studies, T-081), and how many rows' items came from an issue or a finding
// (CountOrigins, T-131).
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

// Note is what the report says under its rows: what each total leaves out. A
// merge whose conflicts were resolved by hand can change the work and is
// passed over (D-249); a fix whose subject forgets the id is not counted.
const Note = "merged as opened passes over commits that change only work item files, and merges, one with conflicts resolved by hand included; reworked counts only fix commits that name the item: a floor."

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
		OID           string    `json:"oid"`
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
        commits(first: 100) { nodes { commit { oid committedDate } } } }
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
	// PR, Hours, After and Work are nil when no pull request was read for
	// it. After is every commit dated after it opened; Work is those of
	// them that changed the work (workCommits).
	PR    *int     `json:"pr"`
	URL   string   `json:"url,omitempty"`
	Hours *float64 `json:"hours"`
	After *int     `json:"commits_after_opening"`
	Work  *int     `json:"work_commits_after_opening"`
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
// rows with a pull request and no commit that changed the work after it
// opened (D-249), over rows with a pull request; nil when no row has one (offline). Reworked counts rows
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
		if r.PR != nil && r.Work != nil {
			mao.add(r.TestsPassed, *r.Work == 0)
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
// with none, each row's PR, Hours, After and Work stay nil.
func Rows(e *state.Engine, merged []PR) ([]Row, error) {
	base := e.Adapter.Base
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
		m, when, err := doneAt(e, base, e.ItemPath(base, id))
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
				n, h, after := pr.Number, round1(pr.MergedAt.Sub(pr.CreatedAt).Hours()), []string{}
				for _, c := range pr.Commits {
					if c.CommittedDate.After(pr.CreatedAt) {
						after = append(after, c.OID)
					}
				}
				work, err := workCommits(e.Root, e.Adapter.ItemsDir, after)
				if err != nil {
					return nil, err
				}
				count := len(after)
				r.PR, r.URL, r.Hours, r.After, r.Work = &n, pr.URL, &h, &count, &work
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

// workCommits is how many of shas changed the work: a commit that is not a
// merge and changes a file outside itemsDir, told by its files and not its
// subject (D-249). One the clone does not hold counts too, since nothing
// here can say it did not.
func workCommits(root, itemsDir string, shas []string) (int, error) {
	if len(shas) == 0 {
		return 0, nil
	}
	// A rename is its two paths, so a file moved into itemsDir shows the
	// path it left. --ignore-missing, which git
	// heeds only before --stdin, leaves out a commit not in the clone.
	// strings.Fields drops an empty sha, whose blank line would end the list.
	list := strings.Join(strings.Fields(strings.Join(shas, "\n")), "\n") + "\n"
	out, err := gitIn(root, list, "log", "--no-show-signature", "--no-walk=unsorted", "--ignore-missing", "--stdin",
		"--root", "--no-renames", "--name-only", "-z", "--format=%x01%H %P")
	if err != nil {
		return 0, err
	}
	// Each commit is "\x01<sha> <parents>", then its paths, the first after
	// a newline, all NUL-terminated; a merge lists no path.
	records := map[string]bool{} // by sha, whether it changed the work
	sha, merge := "", false
	for _, f := range strings.Split(out, "\x00") {
		if head, ok := strings.CutPrefix(f, "\x01"); ok {
			ids := strings.Fields(head)
			sha, merge = ids[0], len(ids) > 2
			records[sha] = false
			continue
		}
		p := strings.TrimPrefix(f, "\n")
		if p != "" && !merge && !strings.HasPrefix(p, itemsDir+"/") {
			records[sha] = true
		}
	}
	n := 0
	for _, s := range shas {
		if work, held := records[s]; work || !held {
			n++
		}
	}
	return n, nil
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
	return gitIn(dir, "", args...)
}

// gitIn runs git in dir with stdin as its input.
func gitIn(dir, stdin string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(stdin)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}
