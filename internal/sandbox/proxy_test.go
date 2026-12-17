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

func TestProxyStop(t *testing.T) {
	t.Parallel()
	port, stop, err := (&Proxy{}).Start()
	if err != nil {
		t.Fatal(err)
	}
	stop()
	stop()
	if c, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port)); err == nil {
		c.Close()
		t.Error("the proxy still listens after stop")
	}
}
