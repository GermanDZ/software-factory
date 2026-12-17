package adapter

import (
	"strings"
	"testing"
)

func TestSessionNetwork(t *testing.T) {
	t.Parallel()
	for _, h := range []string{"not a host", "http://x.test", "x.test:443", "*.x.test", "x.test/path", "-x.test", ""} {
		_, err := Parse([]byte("session:\n  sandbox: true\n  network: [\""+h+"\"]\n"), "f.yml")
		if err == nil || !strings.Contains(err.Error(), "session.network") {
			t.Errorf("network %q under sandbox: err %v, want a session.network refusal", h, err)
		}
		if _, err := Parse([]byte("session:\n  network: [\""+h+"\"]\n"), "f.yml"); err != nil {
			t.Errorf("network %q without sandbox: %v, want it unread", h, err)
		}
	}
	a, err := Parse([]byte("session:\n  sandbox: true\n  network: [proxy.golang.org, Sum.Golang.ORG, localhost]\n"), "f.yml")
	if err != nil {
		t.Fatal(err)
	}
	if !a.Session.Sandbox || len(a.Session.Network) != 3 || len(a.Unknown) != 0 {
		t.Errorf("session read as %+v, unknown %v", a.Session, a.Unknown)
	}
}
