# Build script for JS Fetcher

#!/bin/bash

set -e

echo "Building JS Fetcher..."
go build -o bin/js-fetcher ./cmd/fetcher

echo "✓ Build complete: bin/js-fetcher"
echo ""
echo "Run './bin/js-fetcher --help' to get started"
