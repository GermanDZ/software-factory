// Package gitcat reads git objects through one long-lived
// `git cat-file --batch-command` (T-062): a blob, a tree's entries, an
// object's type, size and sha, or what a revision such as ref^{commit}
// names, each without a process of its own. The process starts on the
// first read and stops after Idle without one, or on Close; a later read
// starts it again. Each read resolves its name when it is made, as a
// separate git call would.
package gitcat

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Idle is how long a reader keeps its process with no read: a command's
// reads come in bursts, and a long-lived caller (the dashboard, factory
// run) is not left holding a process per engine it built.
const Idle = 2 * time.Second

// Object is what the batch printed for one name. Body is nil for Info.
type Object struct {
	SHA  string
	Type string // blob, tree, commit or tag
	Size int64
	Body []byte
}

// Entry is one entry of a tree.
type Entry struct {
	Mode, Name, SHA string
}

// Reader is one `git cat-file --batch-command` in root, safe for
// concurrent use.
type Reader struct {
	root string

	mu    sync.Mutex
	cmd   *exec.Cmd
	in    io.WriteCloser
	out   *bufio.Reader
	last  time.Time
	timer *time.Timer
}

// New is a Reader for the repository at root; no process starts until
// the first read.
func New(root string) *Reader { return &Reader{root: root} }

func (r *Reader) start() error {
	if r.cmd != nil {
		return nil
	}
	cmd := exec.Command("git", "cat-file", "--batch-command")
	cmd.Dir = r.root
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("git cat-file --batch-command: %w", err)
	}
	r.cmd, r.in, r.out = cmd, in, bufio.NewReader(out)
	return nil
}

// Read is the object name names, with its content, as git resolves it: a
// sha, ref, ref:path or rev^{commit}. ok is false when git finds no such
// object, or the name is one the batch cannot be given (empty, or holding
// a newline); the error is for a git that cannot be run or a stream that
// broke, after which the next read starts a new process.
func (r *Reader) Read(name string) (Object, bool, error) { return r.query("contents", name) }

// Info is Read without the content: the sha, type and size.
func (r *Reader) Info(name string) (Object, bool, error) { return r.query("info", name) }

func (r *Reader) query(command, name string) (obj Object, ok bool, err error) {
	if name == "" || strings.ContainsAny(name, "\n\r") {
		return Object{}, false, nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.start(); err != nil {
		return Object{}, false, err
	}
	defer r.touch()
	if _, err := io.WriteString(r.in, command+" "+name+"\n"); err != nil {
		return Object{}, false, r.broke(err)
	}
	head, err := r.out.ReadString('\n')
	if err != nil {
		return Object{}, false, r.broke(err)
	}
	f := strings.Fields(head)
	// <name> missing, <name> ambiguous, or <sha> <type> <size>. The name
	// may hold spaces, so the word that says which is the last.
	if len(f) == 0 {
		return Object{}, false, r.broke(fmt.Errorf("empty header"))
	}
	if last := f[len(f)-1]; last == "missing" || last == "ambiguous" {
		return Object{}, false, nil
	}
	if len(f) != 3 {
		return Object{}, false, r.broke(fmt.Errorf("unexpected header %q", strings.TrimSpace(head)))
	}
	n, err := strconv.ParseInt(f[2], 10, 64)
	if err != nil {
		return Object{}, false, r.broke(fmt.Errorf("unexpected header %q", strings.TrimSpace(head)))
	}
	obj = Object{SHA: f[0], Type: f[1], Size: n}
	if command == "contents" {
		body := make([]byte, n+1) // the content and its trailing newline
		if _, err := io.ReadFull(r.out, body); err != nil {
			return Object{}, false, r.broke(err)
		}
		obj.Body = body[:n]
	}
	return obj, true, nil
}

// touch notes a read and arms the idle stop.
func (r *Reader) touch() {
	r.last = time.Now()
	if r.timer == nil {
		r.timer = time.AfterFunc(Idle, r.idle)
	} else {
		r.timer.Reset(Idle)
	}
}

func (r *Reader) idle() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if time.Since(r.last) < Idle {
		return // a read came after the timer fired; its Reset rearmed it
	}
	_ = r.stop(false)
}

// broke ends a process whose stream went wrong, killing it, since it may
// be blocked writing what was not read; the next read starts a new one.
func (r *Reader) broke(err error) error {
	_ = r.stop(true)
	return fmt.Errorf("git cat-file --batch-command: %w", err)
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
			return nil, false, fmt.Errorf("git cat-file: tree %s is malformed", name)
		}
		es = append(es, Entry{Mode: string(b[:sp]), Name: string(b[sp+1 : nul]), SHA: hex.EncodeToString(b[nul+1 : nul+1+raw])})
		b = b[nul+1+raw:]
	}
	return es, true, nil
}

// Close ends the process, if one runs; a later read starts another.
func (r *Reader) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.timer != nil {
		r.timer.Stop()
	}
	return r.stop(false)
}

// Running reports whether the reader holds a process now.
func (r *Reader) Running() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.cmd != nil
}

func (r *Reader) stop(kill bool) error {
	if r.cmd == nil {
		return nil
	}
	_ = r.in.Close()
	if kill {
		_ = r.cmd.Process.Kill()
	}
	err := r.cmd.Wait()
	r.cmd, r.in, r.out = nil, nil, nil
	if kill {
		return nil
	}
	return err
}
