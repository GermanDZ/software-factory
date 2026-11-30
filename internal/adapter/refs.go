package adapter

import (
	"errors"
	"fmt"
	"strings"
)

// Ref is one ref as Refs listed it.
type Ref struct {
	// Name is the full name, refs/heads/x.
	Name string
	// SHA and Type are what the ref points at: a commit, or a tag object.
	SHA, Type string
	// Symref is the full name a symbolic ref points at, else "".
	Symref string
	// Upstream is a local branch's upstream, full name, else "".
	Upstream string
	// Track is git's %(upstream:track,nobracket): "" in sync, "ahead 1",
	// "behind 2", "ahead 1, behind 2" or "gone".
	Track string
}

// Refs is every ref of a repository, read by one git for-each-ref (T-086,
// D-156). A command lists them once and hands the listing to FromBaseIn
// and to state.NewIn, so the default branch, the base's full name and each
// branch's tip are read without another git process. A listing is a
// snapshot: after a fetch, commit or push the command lists again.
type Refs struct {
	List []Ref
	by   map[string]int
}

// refsFormat is one line per ref, its fields split by tabs, which no ref
// name, sha or track holds.
const refsFormat = "%(refname)\t%(objectname)\t%(objecttype)\t%(symref)\t%(upstream)\t%(upstream:track,nobracket)"

// ListRefs lists every ref of the repository at repo with one git process.
func ListRefs(repo string) (*Refs, error) {
	out, err := git(repo, "for-each-ref", "--format="+refsFormat)
	if err != nil {
		return nil, err
	}
	return ParseRefs(string(out)), nil
}

// ParseRefs reads ListRefs' output.
func ParseRefs(out string) *Refs {
	r := &Refs{by: map[string]int{}}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 6 || f[0] == "" {
			continue
		}
		r.by[f[0]] = len(r.List)
		r.List = append(r.List, Ref{Name: f[0], SHA: f[1], Type: f[2], Symref: f[3], Upstream: f[4], Track: f[5]})
	}
	return r
}

// Get is the ref of that full name.
func (r *Refs) Get(full string) (Ref, bool) {
	i, ok := r.by[full]
	if !ok {
		return Ref{}, false
	}
	return r.List[i], true
}

// DefaultBranch is origin's default branch as refs/remotes/origin/HEAD
// points, else main: DefaultBranch without a git process.
func (r *Refs) DefaultBranch() string {
	if h, ok := r.Get("refs/remotes/origin/HEAD"); ok {
		if b, ok := strings.CutPrefix(h.Symref, "refs/remotes/origin/"); ok && b != "" {
			return b
		}
	}
	return "main"
}

// errUnlisted: the listing cannot answer as git would, so the caller asks
// git, as before T-086.
var errUnlisted = errors.New("not answered by the listing")

// resolve is the full name git rev-parse --symbolic-full-name gives name,
// by git's rules in their order (refs/<name>, refs/tags/<name>,
// refs/heads/<name>, refs/remotes/<name>, refs/remotes/<name>/HEAD), so a
// tag or local branch named origin/<branch> shadows the remote-tracking
// ref here as it does in git. errUnlisted when the listing cannot tell:
// a name with no slash (git reads $GIT_DIR/<name> first, HEAD and the
// like), one no ref has, or a ref that is not a plain commit.
func (r *Refs) resolve(name string) (string, error) {
	if r == nil || !strings.Contains(name, "/") {
		return "", errUnlisted
	}
	cands := []string{name, "refs/" + name, "refs/tags/" + name, "refs/heads/" + name, "refs/remotes/" + name, "refs/remotes/" + name + "/HEAD"}
	if !strings.HasPrefix(name, "refs/") {
		cands = cands[1:] // outside refs/ git reads only all-caps names, which hold no slash
	}
	for _, c := range cands {
		ref, ok := r.Get(c)
		if !ok {
			continue
		}
		if ref.Symref != "" {
			if ref, ok = r.Get(ref.Symref); !ok {
				return "", errUnlisted
			}
		}
		if ref.Type != "commit" {
			return "", errUnlisted
		}
		return c, nil // a symbolic ref by its own name, as git prints it
	}
	return "", errUnlisted
}

// RemoteRef is ResolveBase read from the listing: a base's full
// remote-tracking name, refusing a base git could read as an option and one
// that resolves elsewhere. Where the listing cannot answer, it asks git
// with ResolveBase.
func (r *Refs) RemoteRef(repo, ref string) (string, error) {
	if ref == "" || strings.HasPrefix(ref, "-") {
		return "", fmt.Errorf("base %q is not a ref", ref)
	}
	full, err := r.resolve(ref)
	if err != nil {
		return remoteRef(repo, ref)
	}
	if !strings.HasPrefix(full, "refs/remotes/") {
		return "", fmt.Errorf("base %q is not a remote-tracking branch (it resolves to %q); use origin/<branch>", ref, full)
	}
	return full, nil
}
