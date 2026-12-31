package bridge

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// KeyVar is the environment variable that holds Kaneo's key; it wins over
// the configuration's key_file.
const KeyVar = "FACTORY_BRIDGE_KANEO_KEY"

// config is the bridge's configuration file.
type config struct {
	Kaneo struct {
		URL       string `yaml:"url"` // the routes are under <url>/api
		Workspace string `yaml:"workspace"`
		KeyFile   string `yaml:"key_file"`
		PerMinute int    `yaml:"requests_per_minute"`
		// Accounts are the user ids whose comments and actions count. With
		// none the board only shows.
		Accounts []string `yaml:"accounts"`
		// Assignee is the user id of whom the cards that wait on a person
		// are assigned to. With none nobody is.
		Assignee string `yaml:"assignee"`
	} `yaml:"kaneo"`
	Interval     time.Duration `yaml:"interval"` // from one pass's start to the next's
	Timeout      time.Duration `yaml:"timeout"`  // for one dashboard's answer
	Quiet        time.Duration `yaml:"quiet"`    // from a discussion's last comment to a session, and from a request's last touch to its reading
	Repositories []repository  `yaml:"repositories"`

	key string // Kaneo's, never printed
}

// repository is one dashboard and the project its cards go to.
type repository struct {
	Name      string `yaml:"name"`
	Key       string `yaml:"key"` // the project's key in Kaneo
	Dashboard string `yaml:"dashboard"`
	// RelayFrom is the UTC day from which what is written is relayed; with
	// none no word leaves the board.
	RelayFrom string `yaml:"relay_from"`
	// Start: the bridge may start paid sessions here.
	Start bool `yaml:"start"`

	from time.Time // RelayFrom, zero with none
}

// The dashboard refuses any other Host (D-065 §1).
var dashboardURL = regexp.MustCompile(`^http://127\.0\.0\.1:([1-9][0-9]{0,4})$`)

// readConfig reads and checks a configuration, and Kaneo's key from where
// it says. Every error is found before any request is made.
func readConfig(r io.Reader, getenv func(string) string) (*config, error) {
	c := &config{Interval: 5 * time.Minute, Timeout: 2 * time.Minute, Quiet: time.Minute}
	c.Kaneo.PerMinute = 80
	d := yaml.NewDecoder(r)
	d.KnownFields(true)
	if err := d.Decode(c); errors.Is(err, io.EOF) {
		return nil, errors.New("it is empty")
	} else if err != nil {
		return nil, err
	}
	if d.Decode(new(yaml.Node)) != io.EOF {
		return nil, errors.New("it holds more than one YAML document")
	}
	c.Kaneo.URL = strings.TrimRight(c.Kaneo.URL, "/")
	// The URL is not quoted back: what is wrong with it may be a password.
	u, err := url.Parse(c.Kaneo.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("kaneo.url must be http://<host> or https://<host>, with no user, query or fragment")
	}
	switch {
	case c.Kaneo.Workspace == "":
		return nil, errors.New("kaneo.workspace is missing")
	case c.Kaneo.PerMinute <= 0:
		return nil, errors.New("kaneo.requests_per_minute must be above 0")
	case c.Interval <= 0:
		return nil, errors.New("interval must be above 0")
	case c.Timeout <= 0:
		return nil, errors.New("timeout must be above 0")
	case c.Quiet <= 0:
		return nil, errors.New("quiet must be above 0")
	case slices.ContainsFunc(c.Kaneo.Accounts, func(a string) bool { return strings.TrimSpace(a) == "" }):
		return nil, errors.New("kaneo.accounts holds an empty user id")
	case c.Kaneo.Assignee != "" && strings.TrimSpace(c.Kaneo.Assignee) == "":
		return nil, errors.New("kaneo.assignee holds only blanks: name a user id, or leave it out")
	case len(c.Repositories) == 0:
		return nil, errors.New("repositories is empty")
	}
	seen := map[string]string{}
	for i, r := range c.Repositories {
		if strings.TrimSpace(r.Name) == "" || strings.TrimSpace(r.Key) == "" {
			return nil, fmt.Errorf("repositories[%d] needs a name and a key", i)
		}
		m := dashboardURL.FindStringSubmatch(r.Dashboard)
		if m == nil {
			return nil, fmt.Errorf("%s: dashboard must be http://127.0.0.1:<port>, not %q", r.Name, r.Dashboard)
		}
		if p, _ := strconv.Atoi(m[1]); p > 65535 {
			return nil, fmt.Errorf("%s: dashboard has no such port: %s", r.Name, m[1])
		}
		switch {
		case (r.RelayFrom != "" || r.Start) && len(c.Kaneo.Accounts) == 0:
			return nil, fmt.Errorf("%s: relay_from and start need kaneo.accounts, the user ids of those who are heard", r.Name)
		case r.Start && r.RelayFrom == "":
			return nil, fmt.Errorf("%s: start needs relay_from, the day from which comments are relayed", r.Name)
		case r.RelayFrom != "":
			day, err := time.Parse(time.DateOnly, r.RelayFrom)
			if err != nil {
				return nil, fmt.Errorf("%s: relay_from must be a day, YYYY-MM-DD, not %q", r.Name, r.RelayFrom)
			}
			c.Repositories[i].from = day
		}
		// Kaneo's keys are unique ignoring case.
		for _, k := range []string{"name " + strings.ToLower(r.Name), "key " + strings.ToLower(r.Key), "dashboard " + r.Dashboard} {
			if other, twice := seen[k]; twice {
				return nil, fmt.Errorf("%s and %s have the same %s", other, r.Name, k)
			}
			seen[k] = r.Name
		}
	}
	return c, c.readKey(getenv)
}

func (c *config) readKey(getenv func(string) string) error {
	from := KeyVar
	c.key = strings.TrimSpace(getenv(KeyVar))
	if c.key == "" {
		if c.Kaneo.KeyFile == "" {
			return fmt.Errorf("no key for Kaneo: name a file in kaneo.key_file, or set %s", KeyVar)
		}
		b, err := os.ReadFile(c.Kaneo.KeyFile)
		if err != nil {
			// Without the path, which may be the key itself, pasted there.
			var pe *fs.PathError
			if errors.As(err, &pe) {
				err = pe.Err
			}
			return fmt.Errorf("the file kaneo.key_file names was not read: %w", err)
		}
		from, c.key = "the file kaneo.key_file names", strings.TrimSpace(string(b))
	}
	if c.key == "" || strings.ContainsFunc(c.key, func(r rune) bool { return r <= ' ' || r > '~' }) {
		return fmt.Errorf("%s must hold Kaneo's key and nothing else", from)
	}
	return nil
}
