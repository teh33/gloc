package github

import (
	"fmt"
	"net/url"
	"path"
	"strings"
)

// Repository identifies a GitHub repository and an optional Git reference.
type Repository struct {
	Owner string
	Name  string
	Ref   string
}

// ParseRepository parses a GitHub repository URL. Repository and /tree/<ref>
// URLs are accepted; deeper blob URLs are intentionally rejected.
func ParseRepository(raw string) (Repository, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Repository{}, fmt.Errorf("GitHub repository URL is required")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}

	u, err := url.Parse(raw)
	if err != nil {
		return Repository{}, fmt.Errorf("parse GitHub URL: %w", err)
	}
	if !strings.EqualFold(u.Hostname(), "github.com") {
		return Repository{}, fmt.Errorf("unsupported host %q; expected github.com", u.Hostname())
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return Repository{}, fmt.Errorf("GitHub URL must not contain credentials, a query, or a fragment")
	}

	parts := splitPath(u.EscapedPath())
	if len(parts) < 2 {
		return Repository{}, fmt.Errorf("expected a GitHub repository URL such as https://github.com/owner/repo")
	}

	owner, err := url.PathUnescape(parts[0])
	if err != nil {
		return Repository{}, fmt.Errorf("decode repository owner: %w", err)
	}
	name, err := url.PathUnescape(parts[1])
	if err != nil {
		return Repository{}, fmt.Errorf("decode repository name: %w", err)
	}
	name = strings.TrimSuffix(name, ".git")
	if !validComponent(owner) || !validComponent(name) {
		return Repository{}, fmt.Errorf("invalid GitHub repository owner or name")
	}

	repo := Repository{Owner: owner, Name: name}
	switch {
	case len(parts) == 2:
		return repo, nil
	case len(parts) >= 4 && parts[2] == "tree":
		decoded := make([]string, 0, len(parts)-3)
		for _, part := range parts[3:] {
			value, decodeErr := url.PathUnescape(part)
			if decodeErr != nil {
				return Repository{}, fmt.Errorf("decode Git reference: %w", decodeErr)
			}
			decoded = append(decoded, value)
		}
		repo.Ref = path.Join(decoded...)
		if repo.Ref == "." || repo.Ref == "" {
			return Repository{}, fmt.Errorf("tree URL is missing a Git reference")
		}
		return repo, nil
	default:
		return Repository{}, fmt.Errorf("unsupported GitHub URL path; use a repository URL or /tree/<ref>")
	}
}

func splitPath(escapedPath string) []string {
	trimmed := strings.Trim(escapedPath, "/")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "/")
}

func validComponent(value string) bool {
	return value != "" && value != "." && value != ".." &&
		!strings.ContainsAny(value, "/\\\x00")
}
