package sandbox

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// connect sends one request line to the proxy on port and returns the
// status code it answered and, on a 200, what the tunnel then gives back
// for msg.
func connect(t *testing.T, port int, line, msg string) (int, string) {
	t.Helper()
	c, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, err := io.WriteString(c, line+"\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c)
	resp, err := http.ReadResponse(br, nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, ""
	}
	if _, err := io.WriteString(c, msg+"\n"); err != nil {
		t.Fatal(err)
	}
	got, _ := br.ReadString('\n')
	return resp.StatusCode, strings.TrimSpace(got)
}

func TestProxy(t *testing.T) {
	t.Parallel()
	// An echo server stands for every allowed host.
	echo, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer echo.Close()
	go func() {
		for {
			c, err := echo.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				l, _ := bufio.NewReader(c).ReadString('\n')
				_, _ = io.WriteString(c, "echo "+l)
			}()
		}
	}()
	var mu sync.Mutex
	var dialed, logged []string
	p := &Proxy{
		Allow: []string{"allowed.test", "Mixed.Test"},
		Dial: func(ctx context.Context, network, addr string) (net.Conn, error) {
			mu.Lock()
			dialed = append(dialed, addr)
			mu.Unlock()
			if strings.HasPrefix(addr, "mixed.test") {
				return nil, errors.New("no route")
			}
			return (&net.Dialer{}).DialContext(ctx, network, echo.Addr().String())
		},
		Log: func(s string) { mu.Lock(); logged = append(logged, s); mu.Unlock() },
	}
	port, stop, err := p.Start()
	if err != nil {
		t.Fatal(err)
	}
	defer stop()

	if code, got := connect(t, port, "CONNECT allowed.test:443 HTTP/1.1\r\nHost: allowed.test:443", "hi"); code != 200 || got != "echo hi" {
		t.Errorf("an allowed host: %d %q, want 200 and the tunnel", code, got)
	}
	if code, got := connect(t, port, "CONNECT ALLOWED.TEST:8443 HTTP/1.1\r\nHost: ALLOWED.TEST:8443", "up"); code != 200 || got != "echo up" {
		t.Errorf("an allowed host in upper case on another port: %d %q", code, got)
	}
	for i := 0; i < 2; i++ {
		if code, _ := connect(t, port, "CONNECT denied.test:443 HTTP/1.1\r\nHost: denied.test:443", ""); code != http.StatusForbidden {
			t.Errorf("a host not allowed: %d, want 403", code)
		}
	}
	if code, _ := connect(t, port, "GET http://allowed.test/ HTTP/1.1\r\nHost: allowed.test", ""); code != http.StatusMethodNotAllowed {
		t.Errorf("a GET: %d, want 405", code)
	}
	if code, _ := connect(t, port, "CONNECT mixed.test:443 HTTP/1.1\r\nHost: mixed.test:443", ""); code != http.StatusBadGateway {
		t.Errorf("a dial that fails: %d, want 502", code)
	}
	mu.Lock()
	defer mu.Unlock()
	if want := []string{"sandbox: refused denied.test (not in session.network)"}; fmt.Sprint(logged) != fmt.Sprint(want) {
		t.Errorf("logged %q, want the refusal once: %q", logged, want)
	}
	for _, d := range dialed {
		if strings.HasPrefix(d, "denied.test") {
			t.Errorf("a refused host was dialled: %s", d)
		}
	}
}

// checkStop starts a proxy, stops it twice, and returns an error when the
// listener it opened is not closed. wrap gets that listener and returns the
// one the proxy is given. The check asks the listener, not the port: a child
// another test forks holds a copy of the descriptor until it execs, and a
// dial reaches that copy after the proxy closed its own (BUG-053).
func checkStop(wrap func(*net.TCPListener) net.Listener) error {
	var own *net.TCPListener
	p := &Proxy{Listen: func(network, addr string) (net.Listener, error) {
		l, err := net.Listen(network, addr)
		if err != nil {
			return nil, err
		}
		own = l.(*net.TCPListener)
		return wrap(own), nil
	}}
	_, stop, err := p.Start()
	if err != nil {
		return err
	}
	stop()
	stop()
	// A deadline already past makes Accept on an open listener return at once.
	_ = own.SetDeadline(time.Unix(1, 0))
	c, err := own.Accept()
	if err == nil {
		c.Close()
	}
	if !errors.Is(err, net.ErrClosed) {
		return fmt.Errorf("the proxy still listens after stop: Accept returned %v, want %v", err, net.ErrClosed)
	}
	return nil
}

func TestProxyStop(t *testing.T) {
	t.Parallel()
	if err := checkStop(func(l *net.TCPListener) net.Listener { return l }); err != nil {
		t.Error(err)
	}
}

// openListener is a listener its owner cannot close.
type openListener struct{ net.Listener }

func (openListener) Close() error { return nil }

func TestProxyStopCheck(t *testing.T) {
	t.Parallel()
	t.Run("BUG-053 AC-1: the stop check passes while a duplicate of the closed listener's descriptor is held", func(t *testing.T) {
		var addr string
		err := checkStop(func(l *net.TCPListener) net.Listener {
			addr = l.Addr().String()
			// A child between fork and exec holds the same copy.
			dup, err := l.File()
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { dup.Close() })
			return l
		})
		if err != nil {
			t.Errorf("a proxy that closed its listener: %v", err)
		}
		c, err := net.Dial("tcp", addr)
		if err != nil {
			t.Fatalf("the duplicate does not hold the port open, so this test reproduces nothing: %v", err)
		}
		c.Close()
	})
	t.Run("BUG-053 AC-1: the stop check fails while the proxy's own listener is open", func(t *testing.T) {
		err := checkStop(func(l *net.TCPListener) net.Listener {
			t.Cleanup(func() { l.Close() })
			return openListener{l}
		})
		if err == nil || !strings.Contains(err.Error(), "still listens after stop") {
			t.Errorf("a proxy whose listener outlives stop: %v, want it reported", err)
		}
	})
}
