#!/bin/bash
# Setup git hooks for the Needy project

HOOKS_DIR=".git/hooks"
SCRIPTS_DIR="$(dirname "$0")"

echo "Setting up git hooks..."

# Pre-commit hook
cat > "$HOOKS_DIR/pre-commit" << 'EOF'
#!/bin/bash
# Pre-commit hook: format and lint

echo "Running pre-commit checks..."

# Go formatting
if ! go fmt ./... 2>/dev/null; then
    echo "go fmt failed"
    exit 1
fi

# Go vet
if ! go vet ./... 2>/dev/null; then
    echo "go vet failed"
    exit 1
fi

# GolangCI-Lint
if command -v golangci-lint &> /dev/null; then
    echo "Running golangci-lint..."
    if ! golangci-lint run ./...; then
        echo "golangci-lint failed"
        exit 1
    fi
else
    echo "⚠ golangci-lint not found. Skipping lint check."
    echo "  Install it to catch errors locally: https://golangci-lint.run/usage/install/"
fi

# Check if any files were modified by formatting
if ! git diff --exit-code --quiet; then
    echo "Files were modified by go fmt. Please stage the changes."
    exit 1
fi

echo "Pre-commit checks passed"
EOF
chmod +x "$HOOKS_DIR/pre-commit"

# Post-commit hook
cat > "$HOOKS_DIR/post-commit" << 'EOF'
#!/bin/bash
# Post-commit hook: report test coverage

echo ""
echo "=== Test Coverage Report ==="

# Go unit test coverage
if command -v go &> /dev/null; then
    go test -coverprofile=/tmp/needy-coverage.out ./pkg/... ./internal/... 2>/dev/null
    if [ -f /tmp/needy-coverage.out ]; then
        echo ""
        echo "Go Package Coverage:"
        go tool cover -func=/tmp/needy-coverage.out | tail -1
        rm /tmp/needy-coverage.out
    fi
fi

# Go integration tests
echo ""
echo "Running integration tests..."
go test ./tests/integration/... -count=1 -v 2>&1 | grep -E "^(--- PASS|--- FAIL|PASS|FAIL|ok)"
if [ ${PIPESTATUS[0]} -eq 0 ]; then
    echo "✓ All integration tests passed"
else
    echo "⚠ Some integration tests failed"
fi

echo ""
echo "=== End Coverage Report ==="
echo ""
echo "🚀 Remember to check GitHub Actions: https://github.com/akafred/needy/actions"
echo ""
EOF
chmod +x "$HOOKS_DIR/post-commit"

echo "Git hooks installed successfully!"
echo ""
echo "Hooks installed:"
echo "  - pre-commit: go fmt, go vet"
echo "  - post-commit: test coverage report, integration tests"
