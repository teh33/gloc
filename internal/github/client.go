package github

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultAPIURL = "https://api.github.com"

// Client downloads repository source archives from GitHub.
type Client struct {
	HTTPClient *http.Client
	APIURL     string
	Token      string
	Version    string
}

// Download writes the repository's tar.gz source archive to dst.
func (c Client) Download(ctx context.Context, repo Repository, dst io.Writer) error {
	requestURL, err := c.archiveURL(repo)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return fmt.Errorf("create GitHub request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", userAgent(c.Version))
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	client := c.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 2 * time.Minute}
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("download GitHub archive: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return responseError(resp)
	}
	if _, err := io.Copy(dst, resp.Body); err != nil {
		return fmt.Errorf("read GitHub archive: %w", err)
	}
	return nil
}

func (c Client) archiveURL(repo Repository) (string, error) {
	base := strings.TrimRight(c.APIURL, "/")
	if base == "" {
		base = defaultAPIURL
	}
	u, err := url.Parse(base)
	if err != nil || u.Scheme == "" || u.Host == "" || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("invalid GitHub API URL %q", base)
	}
	archivePath := "/repos/" + url.PathEscape(repo.Owner) + "/" +
		url.PathEscape(repo.Name) + "/tarball"
	if repo.Ref != "" {
		archivePath += "/" + url.PathEscape(repo.Ref)
	}
	return base + archivePath, nil
}

func responseError(resp *http.Response) error {
	const maxErrorBody = 4 << 10
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
	detail := strings.TrimSpace(string(body))
	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("GitHub repository or ref not found (HTTP 404); private repositories require GITHUB_TOKEN or GH_TOKEN")
	}
	if detail != "" {
		return fmt.Errorf("GitHub returned %s: %s", resp.Status, detail)
	}
	return fmt.Errorf("GitHub returned %s", resp.Status)
}

func userAgent(version string) string {
	if version == "" {
		version = "dev"
	}
	return "gloc/" + version
}
