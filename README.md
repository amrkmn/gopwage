# pwage

A Go implementation of [passage](https://github.com/filoSottile/passage) - a password manager using modern [age](https://age-encryption.org/) encryption.

## Features

- **Windows-compatible**: Works on Windows, Linux, and macOS
- **Git-integrated**: Automatically manages your password store with git
- **Age encryption**: Uses modern age encryption (compatible with passage)
- **Single binary**: No dependencies, just one executable
- **Shell completion**: Auto-complete for commands, passwords, and flags
- **Backward compatible**: Uses the same configuration and directory structure as passage

## Installation

### From source

```bash
git clone https://github.com/amrkmn/pwage.git
cd pwage
go install
```

### Build

```bash
go build -o pwage ./cmd/pwage
```

## Usage

Initialize a new password store:

```bash
pwage init
```

Add a password:

```bash
pwage insert mysite.com
```

Retrieve a password:

```bash
pwage show mysite.com
```

Generate a random password:

```bash
pwage generate mysite.com
```

List all passwords:

```bash
pwage ls
```

## Backward Compatibility

gopwage is backward compatible with [passage](https://github.com/filoSottile/passage):
- Uses the same `PASSAGE_DIR` environment variable (defaults to `~/.passage`)
- Compatible with the same age identities and recipients files
- Can use existing passage password stores
- Same command-line interface

## Shell Completion

Generate shell completion:

```bash
# Bash
pwage completion bash > /etc/bash_completion.d/pwage

# Zsh
pwage completion zsh > "${fpath[1]}/_pwage"

# Fish
pwage completion fish > ~/.config/fish/completions/pwage.fish
```

## License

MIT License - same as passage
