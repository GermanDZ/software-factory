package cli

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/GermanDZ/software-factory/internal/state"
)

// auditSample keys each call by the SHA-256 of "<seed>:<id>", sorts by the
// key and keeps the first n (D-A §1): the same seed gives the same sample
// over the same decisions whatever OwnerCalls' order and the Go release.
func auditSample(calls []state.OwnerCall, n int, seed uint64) []state.OwnerCall {
	type keyed struct {
		key [32]byte
		c   state.OwnerCall
	}
	ks := make([]keyed, len(calls))
	for i, c := range calls {
		ks[i] = keyed{sha256.Sum256([]byte(strconv.FormatUint(seed, 10) + ":" + c.ID)), c}
	}
	sort.Slice(ks, func(i, j int) bool { return bytes.Compare(ks[i].key[:], ks[j].key[:]) < 0 })
	if n > len(ks) {
		n = len(ks)
	}
	out := make([]state.OwnerCall, n)
	for i := range out {
		out[i] = ks[i].c
	}
	return out
}

// auditCmd is factory decisions --audit (T-118, D-A, D-B): it samples n
// of the owner judge's calls by seed, writes the sheet at path (refusing
// a file already there, which holds the owner's labels), then prints the
// seed, the sampled count when short of n, each decision as proposed and
// the sheet's path. Nothing is printed before the sheet is written.
func (p *proc) auditCmd(e *state.Engine, calls []state.OwnerCall, n int, seed *uint64, path string) error {
	k := rand.Uint64()
	if seed != nil {
		k = *seed
	}
	sample := auditSample(calls, n, k)
	var sheet strings.Builder
	for _, c := range sample {
		sheet.WriteString(c.ID + "\t\n")
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("decisions --audit: %s already exists; it may hold your labels: name another --out", path)
		}
		return fmt.Errorf("decisions --audit: %w", err)
	}
	if _, err := f.WriteString(sheet.String()); err != nil {
		f.Close()
		return fmt.Errorf("decisions --audit: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("decisions --audit: %w", err)
	}
	fmt.Fprintf(p.stdout, "seed %d\n", k)
	if len(sample) < n {
		fmt.Fprintf(p.stdout, "sampled %d of %d asked\n", len(sample), n)
	}
	for _, c := range sample {
		d := e.AsProposed(c)
		fmt.Fprintf(p.stdout, "\n%s — %s\n", d.ID, d.Title)
		if d.Context != "" {
			fmt.Fprintf(p.stdout, "\n%s\n", d.Context)
		}
		if d.Decision != "" {
			fmt.Fprintf(p.stdout, "\n%s\n", d.Decision)
		}
	}
	fmt.Fprintf(p.stdout, "\nsheet %s\n", path)
	return nil
}

// auditLabels are the labels a sheet line counts with: the owner verdicts.
var auditLabels = map[string]bool{"accept": true, "supersede": true, "person": true}

// auditReadCmd is factory decisions --audit-read (T-118, D-B §2 to §4): it
// reads the sheet's non-empty lines, counts each whose label is an owner
// verdict and whose id the owner judge judged, and prints how many agree
// with the judge's verdict, case-insensitively, each that differs, and how
// many it skipped. It writes nothing and routes nothing (D-001).
func (p *proc) auditReadCmd(calls []state.OwnerCall, path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("decisions --audit-read: %w", err)
	}
	verdict := map[string]string{}
	for _, c := range calls {
		verdict[c.ID] = c.Verdict
	}
	var agree, counted, skipped int
	var differ []string
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		id, label, _ := strings.Cut(line, "\t")
		id, label = strings.TrimSpace(id), strings.TrimSpace(label)
		v, judged := verdict[id]
		if !judged || !auditLabels[strings.ToLower(label)] {
			skipped++
			continue
		}
		counted++
		if strings.EqualFold(label, v) {
			agree++
		} else {
			differ = append(differ, fmt.Sprintf("differ %s owner=%s judge=%s", id, label, v))
		}
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("decisions --audit-read: %s: %w", path, err)
	}
	if counted == 0 {
		fmt.Fprintln(p.stdout, "agree 0/0 (-)")
	} else {
		fmt.Fprintf(p.stdout, "agree %d/%d (%d%%)\n", agree, counted, (agree*200+counted)/(2*counted))
	}
	for _, l := range differ {
		fmt.Fprintln(p.stdout, l)
	}
	fmt.Fprintf(p.stdout, "skipped %d\n", skipped)
	return nil
}
