package testbin

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// within runs f and fails the test when it errs or takes more than ten
// seconds, since what it waits for may hold up every fork of the process.
func within(t *testing.T, what string, f func() error) {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- f() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	case <-time.After(10 * time.Second):
		t.Fatalf("%s: not done after ten seconds", what)
	}
}

// TestWriteFileKeepsForksOut takes syscall.ForkLock, as forkExec does, so it
// is serial: a parallel test's commands would wait on it.
func TestWriteFileKeepsForksOut(t *testing.T) {
	t.Run("BUG-056 AC-1: with a fork under way the helper opens nothing until the fork ends, then writes a program that runs", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "claude")
		done := make(chan error, 1)
		syscall.ForkLock.Lock()
		go func() { done <- WriteFile(p, []byte("#!/bin/sh\necho ran \"$1\"\n"), 0o755) }()
		// Without the lock the file is there within a millisecond or so.
		var early error
		returned := false
		select {
		case early = <-done:
			returned = true
		case <-time.After(300 * time.Millisecond):
		}
		_, statErr := os.Stat(p)
		syscall.ForkLock.Unlock()
		if returned {
			t.Fatalf("WriteFile returned (%v) while a fork was under way", early)
		}
		if !os.IsNotExist(statErr) {
			t.Fatalf("the file was opened while a fork was under way: stat says %v", statErr)
		}
		within(t, "WriteFile, once the fork ended", func() error { return <-done })
		out, err := exec.Command(p, "once").CombinedOutput()
		if err != nil || string(out) != "ran once\n" {
			t.Fatalf("the program printed %q, %v", out, err)
		}
	})

	t.Run("BUG-056 AC-1: while the helper has its file open no fork begins, and one does once the file is closed", func(t *testing.T) {
		// A FIFO holds the helper's write until the test reads, and more than
		// a pipe buffers keeps the file open after the first byte is read.
		p := filepath.Join(t.TempDir(), "fifo")
		if err := syscall.Mkfifo(p, 0o600); err != nil {
			t.Fatal(err)
		}
		body := bytes.Repeat([]byte("x"), 1<<20)
		done := make(chan error, 1)
		go func() { done <- WriteFile(p, body, 0o755) }()
		var r *os.File
		first := make([]byte, 1)
		within(t, "the first byte", func() (err error) {
			if r, err = os.Open(p); err == nil { // once the helper opens it too
				_, err = io.ReadFull(r, first)
			}
			return err
		})
		defer r.Close()
		if syscall.ForkLock.TryLock() {
			syscall.ForkLock.Unlock()
			t.Error("a fork could begin while the helper had its file open")
		}
		var rest []byte
		within(t, "the rest, to the helper's close", func() (err error) {
			rest, err = io.ReadAll(r)
			return err
		})
		if got := append(first, rest...); !bytes.Equal(got, body) {
			t.Errorf("read %d bytes, want the %d written", len(got), len(body))
		}
		within(t, "WriteFile, once its file was read", func() error { return <-done })
		if !syscall.ForkLock.TryLock() {
			t.Fatal("no fork can begin after WriteFile returned")
		}
		syscall.ForkLock.Unlock()
	})

	t.Run("BUG-056 AC-1: a write that fails lets forks go on", func(t *testing.T) {
		if err := WriteFile(filepath.Join(t.TempDir(), "none", "claude"), nil, 0o755); !os.IsNotExist(err) {
			t.Fatalf("WriteFile into a missing directory: %v", err)
		}
		if !syscall.ForkLock.TryLock() {
			t.Fatal("no fork can begin after WriteFile failed")
		}
		syscall.ForkLock.Unlock()
	})
}
