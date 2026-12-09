package adapter

import (
	"strings"
	"testing"
	"time"
)

func TestSessionTimeout(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		yaml string
		want time.Duration
		err  string
	}{
		{"", 2 * time.Hour, ""},
		{"session: {timeout: 0}\n", 0, ""},
		{"session: {timeout: 90m}\n", 90 * time.Minute, ""},
		{"session: {timeout: 2s}\n", 2 * time.Second, ""},
		{"session: {timeout: -1s}\n", 0, "session.timeout is -1s: it must be 0 (no limit) or more"},
		{"session: {timeout: 7200}\n", 0, `session.timeout: "7200" is not a duration`},
		{"session: {timeout: soon}\n", 0, `session.timeout: "soon" is not a duration`},
		{"session: {timeout: [1h]}\n", 0, "session.timeout"},
	} {
		a, err := Parse([]byte("forge: none\n"+c.yaml), "factory.yml")
		if c.err != "" {
			if err == nil || !strings.Contains(err.Error(), c.err) {
				t.Errorf("%q: error %v, want it to contain %q", c.yaml, err, c.err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%q: %v", c.yaml, err)
			continue
		}
		if got := a.Session.Limit(); got != c.want {
			t.Errorf("%q: limit %s, want %s", c.yaml, got, c.want)
		}
	}
	if got := (Session{}).Limit(); got != DefaultSessionTimeout {
		t.Errorf("an unparsed session's limit is %s, want the default", got)
	}
}
