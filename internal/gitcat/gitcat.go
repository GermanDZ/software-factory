// Package gitcat reads git objects through one long-lived
// `git cat-file --batch` (T-062): a blob, a tree's entries, an object's type
// and size, or what a revision such as ref^{commit} names, each without a
// process of its own. A Reader serves one snapshot of the repository: it
// starts on the first read and lives until Close, so an engine opens one and
// a command that writes builds a new engine after its writes.
package gitcat

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
)

// Object is what the batch printed for one name.
type Object struct {
	SHA  string
	Type string // blob, tree, commit or tag
	Body []byte
}

// Entry is one entry of a tree.
type Entry struct {
	Mode, Name, SHA string
}

// Reader is one `git cat-file --batch` in root, safe for concurrent use.
type Reader struct {
	root string

	mu   sync.Mutex
	cmd  *exec.Cmd
	in   io.WriteCloser
	out  *bufio.Reader
	err  error // the start's or a broken stream's error, returned from then on
	done bool
}

// New is a Reader for the repository at root; no process starts until
// the first read.
func New(root string) *Reader { return &Reader{root: root} }

// ErrClosed is returned by a read after Close.
var ErrClosed = errors.New("gitcat: reader closed")

func (r *Reader) start() error {
	if r.done {
		return ErrClosed
	}
	if r.cmd != nil || r.err != nil {
		return r.err
	}
	cmd := exec.Command("git", "cat-file", "--batch")
	cmd.Dir = r.root
	in, err := cmd.StdinPipe()
	if err != nil {
		r.err = err
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		r.err = err
		return err
	}
	if err := cmd.Start(); err != nil {
		r.err = fmt.Errorf("git cat-file --batch: %w", err)
		return r.err
	}
	r.cmd, r.in, r.out = cmd, in, bufio.NewReader(out)
	return nil
}

// Read is the object name names, as `git cat-file --batch` resolves it:
// a sha, ref, ref:path or rev^{commit}. ok is false when git finds no such
// object, or the name is one the batch cannot be given (empty, or holding a
// newline); the error is for a git that cannot be run or a stream that
// broke.
func (r *Reader) Read(name string) (obj Object, ok bool, err error) {
	if name == "" || strings.ContainsAny(name, "\n\r") || strings.TrimSpace(name) != name {
		return Object{}, false, nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.start(); err != nil {
		return Object{}, false, err
	}
	if _, err := io.WriteString(r.in, name+"\n"); err != nil {
		return Object{}, false, r.broke(err)
	}
	head, err := r.out.ReadString('\n')
	if err != nil {
		return Object{}, false, r.broke(err)
	}
	f := strings.Fields(head)
	// <name> missing, <name> ambiguous, or <sha> <type> <size>. The name
	// may hold spaces, so the word that says so is the last.
	if len(f) == 0 {
		return Object{}, false, r.broke(fmt.Errorf("empty header"))
	}
	if last := f[len(f)-1]; last == "missing" || last == "ambiguous" {
		return Object{}, false, nil
	}
	if len(f) != 3 {
		return Object{}, false, r.broke(fmt.Errorf("unexpected header %q", strings.TrimSpace(head)))
	}
	n, err := strconv.Atoi(f[2])
	if err != nil {
		return Object{}, false, r.broke(fmt.Errorf("unexpected header %q", strings.TrimSpace(head)))
	}
	body := make([]byte, n+1) // the content and its trailing newline
	if _, err := io.ReadFull(r.out, body); err != nil {
		return Object{}, false, r.broke(err)
	}
	return Object{SHA: f[0], Type: f[1], Body: body[:n]}, true, nil
}

// broke records a stream error: every later read returns it.
func (r *Reader) broke(err error) error {
	r.err = fmt.Errorf("git cat-file --batch: %w", err)
	r.stop()
	return r.err
}

// Tree is the entries of the tree name names, in git's order; ok is false
// when it names no object or one that is not a tree.
func (r *Reader) Tree(name string) ([]Entry, bool, error) {
	obj, ok, err := r.Read(name)
	if err != nil || !ok || obj.Type != "tree" {
		return nil, false, err
	}
	raw := len(obj.SHA) / 2 // 20 bytes for SHA-1, 32 for SHA-256
	var es []Entry
	b := obj.Body
	for len(b) > 0 {
		sp := bytes.IndexByte(b, ' ')
		nul := bytes.IndexByte(b, 0)
		if sp < 0 || nul < sp || len(b) < nul+1+raw {
			return nil, false, fmt.Errorf("git cat-file --batch: tree %s is malformed", name)
		}
		es = append(es, Entry{Mode: string(b[:sp]), Name: string(b[sp+1 : nul]), SHA: hex.EncodeToString(b[nul+1 : nul+1+raw])})
		b = b[nul+1+raw:]
	}
	return es, true, nil
}

// Close ends the process. A read after Close returns ErrClosed.
func (r *Reader) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.done = true
	return r.stop()
}

func (r *Reader) stop() error {
	if r.cmd == nil {
		return nil
	}
	_ = r.in.Close()
	err := r.cmd.Wait()
	r.cmd, r.in, r.out = nil, nil, nil
	return err
}
