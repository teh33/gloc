package gitrepo

import (
	"fmt"
	"net/url"
	"strings"
)

// Repository identifies a Git repository and an optional Git reference.
type Repository struct {
	URL string
	Ref string
}

// ParseRepository validates a remote HTTP(S) Git repository URL.
func ParseRepository(raw string) (Repository, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Repository{}, fmt.Errorf("repository URL is required")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}

	u, err := url.Parse(raw)
	if err != nil {
		return Repository{}, fmt.Errorf("parse repository URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return Repository{}, fmt.Errorf("unsupported repository URL scheme %q; expected http or https", u.Scheme)
	}
	if u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return Repository{}, fmt.Errorf("repository URL must have a host and no credentials or fragment")
	}
	if u.RawQuery != "" {
		return Repository{}, fmt.Errorf("repository URL must not contain a query")
	}
	if strings.Trim(u.Path, "/") == "" {
		return Repository{}, fmt.Errorf("repository URL must include a repository path")
	}

	// A copied URL may end in a bare question mark, as in git.suckless.org links.
	u.ForceQuery = false
	return Repository{URL: u.String()}, nil
}
