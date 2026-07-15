package github

import "testing"

func TestParseRepository(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		raw  string
		want Repository
	}{
		{"HTTPS URL", "https://github.com/owner/repo", Repository{Owner: "owner", Name: "repo"}},
		{"short URL", "github.com/owner/repo", Repository{Owner: "owner", Name: "repo"}},
		{"Git suffix", "https://github.com/owner/repo.git/", Repository{Owner: "owner", Name: "repo"}},
		{"tree ref", "https://github.com/owner/repo/tree/feature%2Fwork", Repository{Owner: "owner", Name: "repo", Ref: "feature/work"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseRepository(test.raw)
			if err != nil {
				t.Fatalf("ParseRepository() error = %v", err)
			}
			if got != test.want {
				t.Fatalf("ParseRepository() = %#v, want %#v", got, test.want)
			}
		})
	}
}

func TestParseRepositoryRejectsUnsupportedURLs(t *testing.T) {
	t.Parallel()
	inputs := []string{
		"",
		"https://example.com/owner/repo",
		"https://github.com/owner",
		"https://github.com/owner/repo/issues",
		"https://user:pass@github.com/owner/repo",
		"https://github.com/owner/repo?tab=readme",
	}
	for _, input := range inputs {
		if _, err := ParseRepository(input); err == nil {
			t.Errorf("ParseRepository(%q) unexpectedly succeeded", input)
		}
	}
}
