package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	archivepkg "github.com/teh33/gloc/internal/archive"
	githubpkg "github.com/teh33/gloc/internal/github"
	"github.com/teh33/gloc/internal/gitrepo"
	"github.com/teh33/gloc/internal/scc"
)

var version = "dev"

type options struct {
	URL     string
	Ref     string
	SCCArgs []string
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	options, handled, err := parseArgs(args, stdout)
	if handled {
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "gloc: %v\n\n", err)
		printUsage(stderr)
		return 2
	}

	repository, err := gitrepo.ParseRepository(options.URL)
	if err != nil {
		fmt.Fprintf(stderr, "gloc: %v\n", err)
		return 2
	}
	if options.Ref != "" {
		repository.Ref = options.Ref
	}

	temporary, cleanup, err := fetch(ctx, repository)
	if err != nil {
		fmt.Fprintf(stderr, "gloc: %v\n", err)
		return 1
	}
	defer cleanup()

	runner := scc.Runner{Stdin: stdin, Stdout: stdout, Stderr: stderr}
	exitCode, err := runner.Run(ctx, temporary, options.SCCArgs)
	if err != nil {
		fmt.Fprintf(stderr, "gloc: %v\n", err)
		return 1
	}
	return exitCode
}

func fetch(ctx context.Context, repo gitrepo.Repository) (string, func(), error) {
	if githubRepo, err := githubpkg.ParseRepository(repo.URL); err == nil {
		if repo.Ref != "" {
			githubRepo.Ref = repo.Ref
		}
		return downloadGitHub(ctx, githubRepo)
	}

	temporary, err := os.MkdirTemp("", "gloc-*")
	if err != nil {
		return "", nil, fmt.Errorf("create temporary directory: %w", err)
	}
	cleanup := func() { os.RemoveAll(temporary) }
	if err := gitrepo.Clone(ctx, repo, temporary); err != nil {
		cleanup()
		return "", nil, err
	}
	return temporary, cleanup, nil
}

func downloadGitHub(ctx context.Context, repo githubpkg.Repository) (string, func(), error) {
	temporary, err := os.MkdirTemp("", "gloc-*")
	if err != nil {
		return "", nil, fmt.Errorf("create temporary directory: %w", err)
	}
	cleanup := func() { os.RemoveAll(temporary) }
	client := githubpkg.Client{
		Token:   firstSet(os.Getenv("GITHUB_TOKEN"), os.Getenv("GH_TOKEN")),
		Version: version,
	}
	if err := downloadAndExtract(ctx, client, repo, temporary); err != nil {
		cleanup()
		return "", nil, err
	}
	return temporary, cleanup, nil
}

func downloadAndExtract(
	ctx context.Context,
	client githubpkg.Client,
	repo githubpkg.Repository,
	destination string,
) error {
	reader, writer := io.Pipe()
	downloadErr := make(chan error, 1)
	go func() {
		err := client.Download(ctx, repo, writer)
		writer.CloseWithError(err)
		downloadErr <- err
	}()

	extractErr := archivepkg.ExtractTarGz(reader, destination)
	if extractErr != nil {
		reader.CloseWithError(extractErr)
		<-downloadErr
		return extractErr
	}

	_, drainErr := io.Copy(io.Discard, reader)
	reader.CloseWithError(drainErr)
	if downloadResult := <-downloadErr; downloadResult != nil {
		return downloadResult
	}
	return drainErr
}

func parseArgs(args []string, output io.Writer) (options, bool, error) {
	var result options
	for index := 0; index < len(args); index++ {
		arg := args[index]
		if result.URL != "" {
			if arg != "--" || len(result.SCCArgs) > 0 {
				result.SCCArgs = append(result.SCCArgs, arg)
			}
			continue
		}
		handled, err := parseGlocArg(arg, args, &index, &result, output)
		if handled || err != nil {
			return options{}, handled, err
		}
	}
	if result.URL == "" {
		return options{}, false, fmt.Errorf("repository URL is required")
	}
	return result, false, nil
}

func parseGlocArg(
	arg string,
	args []string,
	index *int,
	result *options,
	output io.Writer,
) (bool, error) {
	switch {
	case arg == "-h" || arg == "--help":
		printUsage(output)
		return true, nil
	case arg == "-v" || arg == "--version":
		fmt.Fprintf(output, "gloc %s\n", version)
		return true, nil
	case arg == "--ref":
		*index++
		if *index >= len(args) || args[*index] == "" {
			return false, fmt.Errorf("--ref requires a value")
		}
		result.Ref = args[*index]
	case strings.HasPrefix(arg, "--ref="):
		result.Ref = strings.TrimPrefix(arg, "--ref=")
		if result.Ref == "" {
			return false, fmt.Errorf("--ref requires a value")
		}
	case strings.HasPrefix(arg, "-"):
		return false, fmt.Errorf("unknown gloc option %q", arg)
	default:
		result.URL = arg
	}
	return false, nil
}

func firstSet(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func printUsage(output io.Writer) {
	fmt.Fprintln(output, `Usage: gloc [--ref REF] REPOSITORY_URL [-- SCC_OPTIONS...]

Fetch a Git repository and count it with scc, without retaining a full clone.

Options:
  --ref REF      Count a branch, tag, or commit (overrides a /tree/ URL)
  -h, --help     Show this help
  -v, --version  Show the version

Authentication:
  Set GITHUB_TOKEN or GH_TOKEN to access private repositories or raise API limits.

Examples:
  gloc https://github.com/BurntSushi/ripgrep
  gloc https://git.suckless.org/surf
  gloc --ref 14.1.1 github.com/BurntSushi/ripgrep
  gloc github.com/owner/repo -- --format json --no-gen`)
}
