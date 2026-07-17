package gitrepo

import "testing"

func TestParseRepository(t *testing.T) {
	t.Parallel()
	tests := []struct {
		raw  string
		want string
	}{
		{"https://git.suckless.org/surf?", "https://git.suckless.org/surf"},
		{"git.suckless.org/surf", "https://git.suckless.org/surf"},
		{"https://github.com/owner/repo/tree/main", "https://github.com/owner/repo/tree/main"},
	}
	for _, test := range tests {
		got, err := ParseRepository(test.raw)
		if err != nil {
			t.Fatalf("ParseRepository(%q) error = %v", test.raw, err)
		}
		if got.URL != test.want {
			t.Errorf("ParseRepository(%q).URL = %q, want %q", test.raw, got.URL, test.want)
		}
	}
}

func TestParseRepositoryRejectsUnsafeURLs(t *testing.T) {
	t.Parallel()
	for _, input := range []string{
		"", "file:///tmp/repo", "https://example.com", "https://user:pass@example.com/repo",
		"https://example.com/repo?download=1", "https://example.com/repo#main",
	} {
		if _, err := ParseRepository(input); err == nil {
			t.Errorf("ParseRepository(%q) unexpectedly succeeded", input)
		}
	}
}
