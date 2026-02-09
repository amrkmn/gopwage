# Build the pwage binary
build:
    go build -o bin/pwage ./cmd/pwage

# Build and install to ~/.local/bin
install: build
    @mkdir -p ~/.local/bin
    @cp bin/pwage ~/.local/bin/pwage
    @echo "Installed to ~/.local/bin/pwage"

# Build and install to ~/go/bin
install-go: build
    @mkdir -p ~/go/bin
    @cp bin/pwage ~/go/bin/pwage
    @echo "Installed to ~/go/bin/pwage"

# Clean build artifacts
clean:
    @rm -f bin/pwage
    @go clean
    @echo "Cleaned build artifacts"

# Run tests
test:
    go test ./...

# Format Go code
fmt:
    go fmt ./...

# Run pwage
run: build
    ./bin/pwage

# Generate shell completions
completion:
    @mkdir -p completions
    ./bin/pwage completion bash > completions/pwage.bash
    ./bin/pwage completion zsh > completions/pwage.zsh
    ./bin/pwage completion fish > completions/pwage.fish
    @echo "Generated completions in ./completions/"

# Install completions to shell
install-completion: completion
    @echo "Install manually:"
    @echo "  bash: cp completions/pwage.bash ~/.local/share/bash-completion/completions/pwage"
    @echo "  zsh:   cp completions/pwage.zsh ~/.zsh/completions/_pwage"
    @echo "  fish:  cp completions/pwage.fish ~/.config/fish/completions/pwage.fish"

# Tidy go modules
tidy:
    go mod tidy

# Check for vulnerabilities
check:
    go vet ./...

# Update dependencies
update-deps:
    go get -u ./...
    go mod tidy
