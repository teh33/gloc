package archive

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxFileSize  = 1 << 30
	maxTotalSize = 8 << 30
)

// ExtractTarGz safely extracts a tar.gz stream into destination.
func ExtractTarGz(src io.Reader, destination string) error {
	gz, err := gzip.NewReader(src)
	if err != nil {
		return fmt.Errorf("open GitHub archive: %w", err)
	}
	defer gz.Close()

	reader := tar.NewReader(gz)
	var total int64
	for {
		header, nextErr := reader.Next()
		if nextErr == io.EOF {
			return nil
		}
		if nextErr != nil {
			return fmt.Errorf("read GitHub archive: %w", nextErr)
		}
		total += header.Size
		if header.Size < 0 || header.Size > maxFileSize || total > maxTotalSize {
			return fmt.Errorf("GitHub archive exceeds extraction size limit")
		}
		if err := extractEntry(reader, header, destination); err != nil {
			return err
		}
	}
}

func extractEntry(reader io.Reader, header *tar.Header, destination string) error {
	target, err := safeTarget(destination, header.Name)
	if err != nil {
		return err
	}
	switch header.Typeflag {
	case tar.TypeDir:
		if err := os.MkdirAll(target, 0o755); err != nil {
			return fmt.Errorf("create archive directory: %w", err)
		}
	case tar.TypeReg, tar.TypeRegA:
		return extractFile(reader, target, header.Size)
	case tar.TypeSymlink, tar.TypeLink:
		return nil
	default:
		return nil
	}
	return nil
}

func safeTarget(destination, name string) (string, error) {
	cleanName := filepath.Clean(filepath.FromSlash(name))
	if cleanName == "." || filepath.IsAbs(cleanName) || cleanName == ".." ||
		strings.HasPrefix(cleanName, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("GitHub archive contains unsafe path %q", name)
	}
	target := filepath.Join(destination, cleanName)
	relative, err := filepath.Rel(destination, target)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("GitHub archive contains unsafe path %q", name)
	}
	return target, nil
}

func extractFile(reader io.Reader, target string, size int64) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("create archive directory: %w", err)
	}
	file, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("create archive file: %w", err)
	}
	_, copyErr := io.CopyN(file, reader, size)
	closeErr := file.Close()
	if copyErr != nil {
		return fmt.Errorf("extract archive file: %w", copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close archive file: %w", closeErr)
	}
	return nil
}
