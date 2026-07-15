package archive

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestExtractTarGz(t *testing.T) {
	t.Parallel()
	destination := t.TempDir()
	archive := makeArchive(t, []entry{
		{name: "repo/", kind: tar.TypeDir},
		{name: "repo/main.go", body: "package main\n"},
		{name: "repo/link", kind: tar.TypeSymlink, link: "main.go"},
	})

	if err := ExtractTarGz(bytes.NewReader(archive), destination); err != nil {
		t.Fatalf("ExtractTarGz() error = %v", err)
	}
	content, err := os.ReadFile(filepath.Join(destination, "repo", "main.go"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(content) != "package main\n" {
		t.Fatalf("content = %q", content)
	}
	if _, err := os.Lstat(filepath.Join(destination, "repo", "link")); !os.IsNotExist(err) {
		t.Fatalf("symlink was extracted: %v", err)
	}
}

func TestExtractTarGzRejectsTraversal(t *testing.T) {
	t.Parallel()
	archive := makeArchive(t, []entry{{name: "../escape", body: "bad"}})
	if err := ExtractTarGz(bytes.NewReader(archive), t.TempDir()); err == nil {
		t.Fatal("ExtractTarGz() unexpectedly accepted path traversal")
	}
}

type entry struct {
	name string
	body string
	kind byte
	link string
}

func makeArchive(t *testing.T, entries []entry) []byte {
	t.Helper()
	var buffer bytes.Buffer
	gzipWriter := gzip.NewWriter(&buffer)
	tarWriter := tar.NewWriter(gzipWriter)
	for _, item := range entries {
		kind := item.kind
		if kind == 0 {
			kind = tar.TypeReg
		}
		header := &tar.Header{
			Name: item.name, Mode: 0o644, Size: int64(len(item.body)),
			Typeflag: kind, Linkname: item.link,
		}
		if err := tarWriter.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if _, err := tarWriter.Write([]byte(item.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}
