package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	githubpkg "github.com/teh33/gloc/internal/github"
)

func TestParseArgs(t *testing.T) {
	t.Parallel()
	var output bytes.Buffer
	got, handled, err := parseArgs([]string{
		"--ref", "v1.2.3", "github.com/owner/repo", "--", "--format", "json",
	}, &output)
	if err != nil {
		t.Fatalf("parseArgs() error = %v", err)
	}
	if handled {
		t.Fatal("parseArgs() handled = true")
	}
	if got.URL != "github.com/owner/repo" || got.Ref != "v1.2.3" {
		t.Fatalf("parseArgs() = %#v", got)
	}
	if len(got.SCCArgs) != 2 || got.SCCArgs[0] != "--format" || got.SCCArgs[1] != "json" {
		t.Fatalf("SCCArgs = %#v", got.SCCArgs)
	}
}

func TestDownloadAndExtractReportsArchiveError(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write(bytes.Repeat([]byte("invalid archive"), 1024))
	}))
	defer server.Close()

	client := githubpkg.Client{APIURL: server.URL}
	err := downloadAndExtract(
		context.Background(),
		client,
		githubpkg.Repository{Owner: "owner", Name: "repo"},
		t.TempDir(),
	)
	if err == nil || !strings.Contains(err.Error(), "open GitHub archive") {
		t.Fatalf("downloadAndExtract() error = %v", err)
	}
	if strings.Contains(err.Error(), "closed pipe") {
		t.Fatalf("downloadAndExtract() masked archive error: %v", err)
	}
}

func TestDownloadAndExtractDrainsArchiveStream(t *testing.T) {
	t.Parallel()
	archive := testArchive(t, bytes.Repeat([]byte("x"), 1<<20))
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write(archive)
	}))
	defer server.Close()

	client := githubpkg.Client{APIURL: server.URL}
	err := downloadAndExtract(
		context.Background(),
		client,
		githubpkg.Repository{Owner: "owner", Name: "repo"},
		t.TempDir(),
	)
	if err != nil {
		t.Fatalf("downloadAndExtract() error = %v", err)
	}
}

func testArchive(t *testing.T, trailing []byte) []byte {
	t.Helper()
	var archive bytes.Buffer
	gz := gzip.NewWriter(&archive)
	tarWriter := tar.NewWriter(gz)
	body := []byte("package main\n")
	if err := tarWriter.WriteHeader(&tar.Header{Name: "repo/main.go", Mode: 0o600, Size: int64(len(body))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tarWriter.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return append(archive.Bytes(), trailing...)
}

func TestParseArgsRequiresURL(t *testing.T) {
	t.Parallel()
	if _, _, err := parseArgs(nil, &bytes.Buffer{}); err == nil {
		t.Fatal("parseArgs() unexpectedly succeeded")
	}
}

func TestParseArgsVersion(t *testing.T) {
	t.Parallel()
	var output bytes.Buffer
	_, handled, err := parseArgs([]string{"--version"}, &output)
	if err != nil || !handled {
		t.Fatalf("parseArgs() handled = %v, error = %v", handled, err)
	}
	if output.String() != "gloc "+version+"\n" {
		t.Fatalf("version output = %q", output.String())
	}
}
