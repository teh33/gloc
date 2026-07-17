# gloc

Count lines of code in a remote Git repository without retaining its Git history.

`gloc` fetches a repository into a temporary directory, runs
[`scc`](https://github.com/boyter/scc), prints its output, and removes the
source. GitHub repositories use source archives. Other HTTP(S) Git hosts use a
shallow clone. Private GitHub repositories are supported with a token.

## Install

### Homebrew

```sh
brew install teh33/gloc/gloc
```

The formula installs `scc` automatically.

### From source

```sh
go install github.com/teh33/gloc/cmd/gloc@latest
```

Install `scc` separately and ensure it is in `PATH`:

```sh
brew install scc
```

## Usage

```text
Usage: gloc [--ref REF] REPOSITORY_URL [-- SCC_OPTIONS...]
```

Count a repository's default branch:

```sh
gloc https://github.com/BurntSushi/ripgrep
```

Count a repository from another HTTP(S) Git host:

```sh
gloc https://git.suckless.org/surf
```

Count a branch, tag, or commit:

```sh
gloc --ref 14.1.1 github.com/BurntSushi/ripgrep
```

Pass options through to `scc` after the repository URL:

```sh
gloc github.com/BurntSushi/ripgrep -- --format json --no-gen
```

A GitHub `/tree/` URL can also select a ref:

```sh
gloc https://github.com/BurntSushi/ripgrep/tree/14.1.1
```

For private repositories, set `GITHUB_TOKEN` or `GH_TOKEN` to a token with
repository read access. `GITHUB_TOKEN` takes precedence when both are set.

## How it works

`gloc` uses GitHub's repository archive API for GitHub URLs. This avoids a Git
checkout and does not download commit history or create a `.git` directory.
Other HTTP(S) repository URLs use `git clone --depth 1`; their `.git` directory
is removed before `scc` runs, and `git` must be available in `PATH`.

The source still has to be downloaded locally so `scc` can inspect it.

GitHub source snapshots do not expand Git submodules or fetch Git LFS object
contents. Those files therefore are not included in the count. Symlinks in
snapshots are skipped during extraction.

## License

[MIT](LICENSE)
