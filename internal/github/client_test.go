package github

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientDownload(t *testing.T) {
	t.Parallel()
	var requestPath, authorization, agent string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requestPath = request.URL.EscapedPath()
		authorization = request.Header.Get("Authorization")
		agent = request.Header.Get("User-Agent")
		_, _ = io.WriteString(writer, "archive")
	}))
	defer server.Close()

	client := Client{APIURL: server.URL, Token: "secret", Version: "v1.2.3"}
	var destination strings.Builder
	err := client.Download(context.Background(), Repository{
		Owner: "owner", Name: "repo", Ref: "feature/work",
	}, &destination)
	if err != nil {
		t.Fatalf("Download() error = %v", err)
	}
	if requestPath != "/repos/owner/repo/tarball/feature%2Fwork" {
		t.Errorf("request path = %q", requestPath)
	}
	if authorization != "Bearer secret" {
		t.Errorf("authorization = %q", authorization)
	}
	if agent != "gloc/v1.2.3" {
		t.Errorf("user agent = %q", agent)
	}
	if destination.String() != "archive" {
		t.Errorf("destination = %q", destination.String())
	}
}

func TestClientDownloadReportsNotFound(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	client := Client{APIURL: server.URL}
	err := client.Download(context.Background(), Repository{Owner: "owner", Name: "missing"}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "private repositories require") {
		t.Fatalf("Download() error = %v", err)
	}
}
