# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

JS Fetcher is a CLI tool written in Go that downloads JavaScript files from websites for security analysis. It uses **Playwright headless browser with network request interception** to capture ALL JavaScript files, including dynamically loaded scripts, lazy-loaded chunks, and service workers.

The tool is designed to pair with JS Secrets Scanner for automated security workflows.

## Build and Run Commands

```bash
# Build the project
./build.sh
# OR
go build -o bin/js-fetcher ./cmd/fetcher

# Install Playwright browsers (REQUIRED - one-time setup)
go run github.com/playwright-community/playwright-go/cmd/playwright@latest install --with-deps

# Run the tool (domain filtering is enabled by default)
./bin/js-fetcher https://example.com -o ./downloaded_js 

# Run with verbose output (shows each captured JS URL)
./bin/js-fetcher https://example.com -v

# Run with custom user agent
./bin/js-fetcher https://example.com --user-agent "MyBot/1.0"

# Run in batch mode (process multiple URLs from a file)
./bin/js-fetcher -f domains.txt -o ./output

# Batch mode with verbose output
./bin/js-fetcher -f domains.txt -o ./output -v
```

**Domain Filtering (Enabled by Default):**
- Domain filtering is **always enabled** - only JavaScript from the same domain and its subdomains is downloaded
- Example: `https://example.com` will only capture JS from `example.com` and `*.example.com`
- Third-party CDN scripts (Google Analytics, jQuery CDN, etc.) are excluded
- This focuses the tool on first-party code for security analysis

**Batch Mode:**
- Use `-f` or `--file` to specify a file containing URLs (one per line)
- Output is automatically organized into separate folders per domain
- Example: `https://example.com` → `output/example.com/`
- Comments (lines starting with `#`) and empty lines are ignored
- Each domain is processed sequentially with error handling

## Architecture

### Entry Point
- `cmd/fetcher/main.go` - CLI entry point using cobra framework
  - Handles flag parsing (`-o`, `-u`, `-v`, `-f`)
  - Supports two modes: single URL mode and batch mode (via `-f` flag)
  - **Single URL mode**: Processes one URL passed as argument
  - **Batch mode**: Reads URLs from file, creates domain-specific output folders
  - **Domain filtering**: Always enabled (FilterDomain: true) - only downloads JS from same domain/subdomains
  - `processSingleURL()`: Handles fetching for a single URL
  - `runBatchMode()`: Orchestrates batch processing with error handling
  - `getDomainFolder()`: Extracts hostname from URL for folder naming
  - `readURLsFromFile()`: Parses input file, skips comments and empty lines
  - Creates `CrawlOptions` struct with user preferences
  - Resolves output directory to absolute path before passing to crawler
  - Always uses headless browser mode (no fallback)

### Core Logic
- `internal/crawler/crawler.go` - Main orchestration
  - `Crawler` struct with configurable UserAgent and Timeout
  - `CrawlOptions` struct controls timeout, user agent, verbosity, and domain filtering
  - `Crawl()` orchestrates: launch browser → fetch JS URLs → download files
  - `downloadJSFiles()` handles file download, naming, and deduplication
  - Filename deduplication appends Unix nanosecond timestamp when files with same name exist

### Domain Filtering
- `internal/crawler/domain.go` - Domain extraction and filtering logic
  - `extractBaseDomain()` extracts base domain from URL (e.g., `b2b.example.com` → `example.com`)
  - Handles two-part TLDs (e.g., `co.uk`, `com.au`)
  - `isSubdomainOf()` checks if URL belongs to domain or its subdomains
  - `shouldIncludeURL()` applies filtering logic based on `FilterDomain` option

### JavaScript Detection

**Playwright Mode (Only Mode):**
- `internal/crawler/playwright.go` - Headless browser with network interception
  - `FetchJSURLsPlaywright()` launches Chromium and intercepts network requests
  - Captures ALL JavaScript requests (dynamic imports, lazy-loaded chunks, service workers)
  - Uses `page.On("request")` to intercept `resourceType == "script"`
  - Waits for `WaitUntilStateNetworkidle` + 2-second buffer for late scripts
  - Requires: `github.com/playwright-community/playwright-go` + browser binaries (~500MB)
  - Respects custom user agent in browser context
  - Thread-safe URL collection using `sync.Mutex`

### How It Works

1. **Launch Browser**: Starts Chromium in headless mode with custom timeout
2. **Create Context**: Sets up browser context with custom user agent
3. **Set Up Interceptor**: Registers listener for all network requests
4. **Filter Requests**: Captures only requests where `resourceType == "script"`
5. **Navigate**: Goes to target URL and waits for network idle
6. **Wait Buffer**: Additional 2-second wait for late-loading scripts
7. **Deduplicate**: Uses map to ensure unique URLs
8. **Download**: Downloads all captured JavaScript files

### Key Behavior Details
- Default User-Agent: `JSFetcher/1.0`
- Browser timeout: 30 seconds
- Network idle wait: Until no network activity for 500ms
- Additional buffer: 2 seconds after network idle
- Output directory created with 0755 permissions if it doesn't exist
- Query parameters stripped from filenames (e.g., `app.js?v=123` → `app.js`)
- Failed downloads log errors but don't stop the entire process
- Downloaded files tracked in slice and count reported at end
- Verbose mode shows each captured JS URL in real-time

## What Gets Captured

The network interception approach captures:
- ✅ Static `<script src>` tags in HTML
- ✅ Dynamic imports (`import('./module.js')`)
- ✅ Lazy-loaded chunks from code splitting
- ✅ Service worker scripts
- ✅ Scripts loaded via fetch/XHR
- ✅ Conditionally loaded polyfills
- ✅ Any JavaScript requested by the browser

## Perfect For

- Single-Page Applications (React, Vue, Angular)
- Next.js, Nuxt.js, Gatsby sites
- Progressive Web Apps (PWAs)
- Any site with code splitting
- Modern web apps with dynamic imports

## Dependencies

- `github.com/spf13/cobra` - CLI framework
- `github.com/fatih/color` - Terminal color output
- `github.com/playwright-community/playwright-go` - Headless browser automation
- Go 1.22.2 (specified in go.mod)

## Important Notes

### Playwright Installation Required

Users MUST install Playwright browsers before using the tool:
```bash
go run github.com/playwright-community/playwright-go/cmd/playwright@latest install --with-deps
```

This downloads ~500MB of browser binaries. The `--with-deps` flag installs system dependencies on Linux.

### Performance Characteristics

- **Startup time**: ~1-2 seconds to launch browser
- **Page load**: ~3-8 seconds depending on site complexity
- **Total time**: ~5-10 seconds per URL
- **Memory usage**: ~200-500MB during operation
- **Browser overhead**: Significantly slower than regex parsing, but captures 10-100x more files

### Error Handling

If Playwright is not installed, the tool will fail with:
```
failed to start playwright: ...
```

Users should see clear error and install instructions in the help text.

## Use Case

Typical workflow mentioned in README:
```bash
# Step 1: Fetch ALL JS files from a website (including dynamic chunks)
js-fetcher https://target-app.com -o ./downloaded

# Step 2: Scan the downloaded files for secrets
js-secrets-scanner -d ./downloaded
```

## Testing Notes

When testing changes:
- Ensure Playwright is installed before testing
- Test with both static sites (example.com) and SPAs (react.dev)
- Verify verbose logging shows captured requests
- Test user agent customization
- Check filename deduplication with duplicate script names
- Test timeout handling with slow pages
- Verify graceful handling of failed downloads (continues with other files)

## Common Development Tasks

**Test on a SPA:**
```bash
./bin/js-fetcher https://react.dev -o /tmp/react-test -v
# Should capture many dynamic chunks
```

**Test on static site:**
```bash
./bin/js-fetcher https://example.com -o /tmp/example-test
# Should work even with no JavaScript
```

**Verify installation check:**
```bash
# Uninstall browsers: rm -rf ~/Library/Caches/ms-playwright (macOS)
./bin/js-fetcher https://example.com
# Should fail with clear error about missing Playwright
```
