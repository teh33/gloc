# gloc

Count lines of code in a GitHub repository without cloning its Git history.

`gloc` downloads a source snapshot to a temporary directory, runs
[`scc`](https://github.com/boyter/scc), prints its output, and removes the
snapshot. It supports public and private GitHub repositories.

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
Usage: gloc [--ref REF] GITHUB_URL [-- SCC_OPTIONS...]
```

Count a repository's default branch:

```sh
gloc https://github.com/BurntSushi/ripgrep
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

`gloc` uses GitHub's repository archive API. This avoids a Git checkout and
does not download commit history or create a `.git` directory. The source
snapshot still has to be downloaded locally so `scc` can inspect it.

GitHub source snapshots do not expand Git submodules or fetch Git LFS object
contents. Those files therefore are not included in the count. Symlinks in
snapshots are skipped during extraction.

## License

[MIT](LICENSE)
