# gopwage (Go)

A Windows-compatible implementation of passage - a password manager using modern [age](https://age-encryption.org/) encryption.

## Quick Start

```bash
# Build
go build ./cmd/passage

# Initialize (generates key + git repo)
./passage init

# Add a password
./passage insert email/gmail

# Show it
./passage show email/gmail
./passage show -c email/gmail  # Copy to clipboard
```

## Installation

```bash
go install github.com/amrkmn/passage/cmd/passage@latest
```

Or download the binary from releases.

## Commands

| Command | Description | Example |
|---------|-------------|---------|
| `init` | Generate age key and init git | `passage init` |
| `show` | Display password | `passage show -c email/gmail` |
| `insert` | Add password | `passage insert email/gmail` |
| `generate` | Generate random password | `passage generate -c email/gmail` |
| `ls` | List passwords | `passage ls email/` |
| `rm` | Remove password | `passage rm email/gmail` |
| `mv` | Rename/move | `passage mv old new` |
| `cp` | Copy | `passage cp email/gmail backup/gmail` |
| `git` | Run git commands | `passage git push` |
| `version` | Show version | `passage version` |

### Show Options
```bash
passage show email/gmail          # Print password
passage show -c email/gmail       # Copy to clipboard (clears after 45s)
passage show -q email/gmail       # Show as QR code
passage show -c -l 2 email/gmail  # Copy line 2 (for 2FA)
```

### Generate Options
```bash
passage generate email/gmail      # Generate 25 char password
passage generate -l 50 email/gmail # Generate 50 char
passage generate -n email/gmail   # No symbols (alphanumeric only)
passage generate -i email/gmail   # Update only first line
```

### Insert Options
```bash
passage insert email/gmail        # Hidden input
passage insert -e email/gmail     # Echo input (visible)
passage insert -m email/gmail     # Multi-line input
passage insert -f email/gmail     # Force overwrite
```

## Configuration

Set these environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `PASSAGE_DIR` | `~/.passage/store` | Password store location |
| `PASSAGE_IDENTITIES_FILE` | `~/.passage/identities` | Age key file |
| `PASSWORD_STORE_CLIP_TIME` | `45` | Clipboard clear time (seconds) |
| `PASSWORD_STORE_GENERATED_LENGTH` | `25` | Default password length |

**Windows paths:** Uses `%USERPROFILE%\.passage\store`

## File Structure

```
~/.passage/
├── store/                 # Password store (git repo)
│   ├── email/
│   │   └── gmail.age
│   └── work/
│       └── github.age
├── identities             # Your age private key
└── extensions/            # Extensions
```

## Sharing Passwords

Add recipients to `.age-recipients` files in your store:

```bash
# ~/.passage/store/team/.age-recipients
age1ql3z7yy3m...  # Your key
age1xyz...        # Coworker's key
```

Recipients files are hierarchical - put them in subdirectories for fine-grained access.

## Features

- **Modern crypto**: Uses age instead of GPG
- **Cross-platform**: Native Windows support
- **Git integration**: Auto-commits all changes
- **No dependencies**: Single binary
- **Compatible**: Works with original passage stores
- **QR codes**: For 2FA secrets
- **Clipboard**: Auto-clears after timeout

## Building

```bash
git clone https://github.com/amrkmn/passage
cd passage
go build ./cmd/passage
```

## License

GPL v3+ (same as original passage)
