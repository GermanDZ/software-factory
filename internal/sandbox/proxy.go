package sandbox

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// Proxy is one session's CONNECT proxy (D-218): it listens on loopback
// only and tunnels a CONNECT to a host in Allow, on any port; any other
// host is refused 403, any other method 405, a failed dial 502.
type Proxy struct {
	Allow []string
	// Dial reaches an allowed host; nil is a net.Dialer with a 10 s
	// timeout.
	Dial func(ctx context.Context, network, addr string) (net.Conn, error)
	// Listen opens the loopback port; nil is net.Listen.
	Listen func(network, addr string) (net.Listener, error)
	// Log is told, once per host, that a host was refused.
	Log func(string)

	mu      sync.Mutex
	refused map[string]bool
	conns   map[net.Conn]bool
	closed  bool
}

// Start listens on 127.0.0.1 on a free port and serves until stop is
// called; stop closes the listener and every tunnel still open.
func (p *Proxy) Start() (port int, stop func(), err error) {
	listen := p.Listen
	if listen == nil {
		listen = net.Listen
	}
	l, err := listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, nil, err
	}
	p.mu.Lock()
	p.conns, p.refused = map[net.Conn]bool{}, map[string]bool{}
	p.mu.Unlock()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			if !p.track(c) {
				c.Close()
				return
			}
			go p.serve(c)
		}
	}()
	var once sync.Once
	stop = func() {
		once.Do(func() {
			l.Close()
			p.mu.Lock()
			p.closed = true
			for c := range p.conns {
				c.Close()
			}
			p.mu.Unlock()
		})
	}
	return l.Addr().(*net.TCPAddr).Port, stop, nil
}

// track adds c to the open connections; false once stopped.
func (p *Proxy) track(c net.Conn) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return false
	}
	p.conns[c] = true
	return true
}

func (p *Proxy) untrack(c net.Conn) {
	p.mu.Lock()
	delete(p.conns, c)
	p.mu.Unlock()
	c.Close()
}

// Allowed says whether host, lower-cased, is one of allow's entries.
func Allowed(allow []string, host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	return slices.ContainsFunc(allow, func(a string) bool { return strings.ToLower(a) == host })
}

func (p *Proxy) serve(c net.Conn) {
	defer p.untrack(c)
	_ = c.SetReadDeadline(time.Now().Add(30 * time.Second))
	br := bufio.NewReader(c)
	req, err := http.ReadRequest(br)
	if err != nil {
		return
	}
	_ = c.SetReadDeadline(time.Time{})
	if req.Method != http.MethodConnect {
		reply(c, http.StatusMethodNotAllowed, "only CONNECT is served (D-218)")
		return
	}
	host, port, err := net.SplitHostPort(req.Host)
	if err != nil {
		reply(c, http.StatusBadRequest, "CONNECT needs host:port")
		return
	}
	if !Allowed(p.Allow, host) {
		p.refuse(host)
		reply(c, http.StatusForbidden, host+" is not in session.network")
		return
	}
	dial := p.Dial
	if dial == nil {
		dial = (&net.Dialer{Timeout: 10 * time.Second}).DialContext
	}
	up, err := dial(context.Background(), "tcp", net.JoinHostPort(host, port))
	if err != nil {
		reply(c, http.StatusBadGateway, err.Error())
		return
	}
	if !p.track(up) {
		up.Close()
		return
	}
	defer p.untrack(up)
	if _, err := io.WriteString(c, "HTTP/1.1 200 Connection established\r\n\r\n"); err != nil {
		return
	}
	done := make(chan struct{}, 2)
	go func() {
		_, _ = br.WriteTo(up) // what the client sent after the request, then the rest
		if cw, ok := up.(interface{ CloseWrite() error }); ok {
			_ = cw.CloseWrite()
		}
		done <- struct{}{}
	}()
	go func() {
		_, _ = io.Copy(c, up)
		if cw, ok := c.(interface{ CloseWrite() error }); ok {
			_ = cw.CloseWrite()
		}
		done <- struct{}{}
	}()
	<-done
	<-done
}

// refuse logs host's refusal, once per proxy.
func (p *Proxy) refuse(host string) {
	p.mu.Lock()
	first := !p.refused[host]
	p.refused[host] = true
	p.mu.Unlock()
	if first && p.Log != nil {
		p.Log("sandbox: refused " + host + " (not in session.network)")
	}
}

func reply(c net.Conn, code int, msg string) {
	_, _ = fmt.Fprintf(c, "HTTP/1.1 %d %s\r\nContent-Type: text/plain\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s\n", code, http.StatusText(code), len(msg)+1, msg)
}
