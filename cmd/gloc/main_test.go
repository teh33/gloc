package main

import (
	"bytes"
	"testing"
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
