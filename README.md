# JS Fetcher

A powerful CLI tool to download JavaScript files from websites using headless browser technology for comprehensive analysis.

## Features

- 🌐 Fetch JavaScript files from any webpage
- 🚀 **Headless browser detection** - Captures ALL JavaScript including dynamically loaded scripts
- 💾 Downloads files to a specified directory
- 🔗 Handles relative and absolute URLs
- 📦 Captures dynamic imports, lazy-loaded chunks, and service workers
- ⚡ Network request interception for complete coverage
- 📋 **Batch mode** - Process multiple URLs from a file with organized output per domain

## Installation

### Prerequisites

This tool requires Playwright browser binaries. After building, you need to install them once:

```bash
go run github.com/playwright-community/playwright-go/cmd/playwright@latest install --with-deps
```

### Build from source

```bash
git clone https://github.com/yourusername/js-fetcher
cd js-fetcher
go build -o bin/js-fetcher ./cmd/fetcher

# Install Playwright browsers (required, one-time setup)
go run github.com/playwright-community/playwright-go/cmd/playwright@latest install --with-deps
```

### Quick install

```bash
go install github.com/yourusername/js-fetcher/cmd/fetcher@latest

# Install Playwright browsers (required, one-time setup)
go run github.com/playwright-community/playwright-go/cmd/playwright@latest install --with-deps
```

## Usage

**Note:** By default, JS Fetcher only downloads JavaScript from the same domain and its subdomains. This excludes third-party CDN scripts (like Google Analytics, jQuery CDN, etc.) and focuses on first-party code.

Basic usage:

```bash
js-fetcher https://example.com
```

Specify output directory:

```bash
js-fetcher https://example.com -o /path/to/output
```

Verbose output (see each captured request):

```bash
js-fetcher https://example.com -v
```

Custom user agent:

```bash
js-fetcher https://example.com --user-agent "MyBot/1.0"
```

**Batch mode** (process multiple URLs from a file):

```bash
# Process all URLs in domains.txt
js-fetcher -f domains.txt -o ./output

# With verbose output
js-fetcher -f domains.txt -o ./output -v
```

The input file should contain one URL per line:
```
https://example.com
https://b2b.altrarunning.com
https://myapp.com
# Lines starting with # are ignored
```

Output will be organized by domain:
```
output/
├── example.com/
│   ├── app.js
│   └── bundle.js
├── b2b.altrarunning.com/
│   ├── main.js
│   └── vendor.js
└── myapp.com/
    └── script.js
```

### Options

- `-o, --out`: Output directory for downloaded files (default: `./downloaded_js`)
- `-u, --user-agent`: Custom User-Agent string (default: `JSFetcher/1.0`)
- `-v, --verbose`: Enable verbose output (shows each captured JS request)
- `-f, --file`: File containing list of URLs (one per line) for batch processing
- `--version`: Show version information
- `-h, --help`: Show help

### Domain Filtering

**Domain filtering is enabled by default** - only JavaScript from the same domain and its subdomains will be downloaded.

**Example with `https://b2b.altrarunning.com`:**
- ✅ Includes: `altrarunning.com`, `*.altrarunning.com`
- ✅ Includes: `b2b.altrarunning.com`, `api.altrarunning.com`, `cdn.altrarunning.com`
- ❌ Excludes: `cloudflare.com`, `googleapis.com`, `cdn.jsdelivr.net`

**Benefits:**
- Excludes third-party analytics and tracking scripts
- Focus on first-party code for security analysis
- Reduces noise from CDN-hosted libraries
- Analyzes only your own organization's JavaScript

**Note:** If you need ALL scripts including third-party libraries, you'll need to modify the tool's default behavior.

## Example

```bash
$ js-fetcher https://react.dev -o ./js_files -v

    ___  _____   ______    _       _               
   |_  |/  ___|  |  ___|  | |     | |              
     | |\ '--.   | |_ ___ | |_ ___| |__   ___ _ __ 
     | | '--. \  |  _/ _ \| __/ __| '_ \ / _ \ '__|
 /\__/ /\__/ /  | ||  __/| || (__| | | |  __/ |   
 \____/\____/   \_| \___| \__\___|_| |_|\___|_|   
                                                  
   JS Fetcher - Download JS for Scanning

🔗 Target URL: https://react.dev
📁 Output Dir: /path/to/js_files
🌐 Mode: Headless Browser (Playwright)

Fetching https://react.dev...
Using headless browser for JavaScript detection
Navigating to https://react.dev with headless browser...
  Captured JS: https://react.dev/_next/static/chunks/webpack.js
  Captured JS: https://react.dev/_next/static/chunks/framework.js
  Captured JS: https://react.dev/_next/static/chunks/main.js
  Captured JS: https://react.dev/_next/static/chunks/pages/_app.js
  Captured JS: https://react.dev/_next/static/chunks/lazy-chunk-123.js
Captured 45 JavaScript URLs from network traffic
Found 45 JavaScript files. Downloading...
  Downloading https://react.dev/_next/static/chunks/webpack.js -> webpack.js
  Downloading https://react.dev/_next/static/chunks/framework.js -> framework.js
  ...

✓ Successfully downloaded 45 files to /path/to/js_files
```

## How It Works

JS Fetcher uses **Playwright headless browser** with **network request interception** to capture ALL JavaScript files that a webpage loads:

1. Launches Chromium browser in headless mode
2. Sets up network request listener
3. Navigates to the target URL
4. Intercepts all requests with `resourceType == "script"`
5. Waits for network to be idle + 2 second buffer
6. Downloads all captured JavaScript URLs

This approach captures:
- Static `<script src="...">` tags
- Dynamically imported modules (`import()`)
- Lazy-loaded chunks (code splitting)
- Service workers
- Scripts loaded via `fetch()` or `XMLHttpRequest`

## Use Cases

- Download JavaScript files for security analysis
- Collect JS files before scanning with [JS Secrets Scanner](https://github.com/yourusername/js-secrets-scanner)
- Archive JavaScript assets from web applications
- Comprehensive JS collection from Single-Page Applications (SPAs)
- Automated security testing workflows

## Companion Tool

This tool pairs well with **JS Secrets Scanner** - a tool that scans JavaScript files for sensitive information like API keys, passwords, and credentials using AI.

Workflow example:
```bash
# Step 1: Fetch ALL JS files from a website (including dynamic chunks)
js-fetcher https://target-app.com -o ./downloaded

# Step 2: Scan the downloaded files for secrets
js-secrets-scanner -d ./downloaded
```

## Technical Details

- **Language**: Go 1.22.2+
- **Browser**: Chromium (via Playwright)
- **Dependencies**: 
  - `github.com/spf13/cobra` - CLI framework
  - `github.com/fatih/color` - Colored output
  - `github.com/playwright-community/playwright-go` - Headless browser automation
- **Detection Method**: Network request interception (`page.On("request")`)
- **Captured Resource Types**: JavaScript files (`resourceType == "script"`)
- **Wait Strategy**: `WaitUntilStateNetworkidle` + 2-second buffer for late-loading scripts

## Why Headless Browser?

Traditional regex-based tools only find static `<script src>` tags in HTML. Modern web applications (SPAs built with React, Vue, Angular) load most of their JavaScript dynamically after the initial page load.

**JS Fetcher captures:**
- ✅ Initial script tags in HTML
- ✅ Dynamically imported modules
- ✅ Lazy-loaded chunks (code splitting)
- ✅ Service workers
- ✅ Scripts loaded after user interaction
- ✅ Conditionally loaded polyfills

**Perfect for:**
- React, Vue, Angular applications
- Next.js, Nuxt.js, Gatsby sites
- Progressive Web Apps (PWAs)
- Any modern SPA with code splitting
- Sites using dynamic imports

## System Requirements

- Go 1.22.2 or higher
- ~500MB disk space for Playwright browsers
- Linux, macOS, or Windows
- On Linux: System dependencies installed via `--with-deps` flag

## Performance

- **Speed**: ~5-10 seconds per page (depends on page complexity)
- **Memory**: ~200-500MB during browser operation
- **Disk**: Browser binaries ~500MB (one-time installation)

## Limitations

- Requires Playwright browser binaries installation
- Slower than simple HTML parsing (but much more comprehensive)
- Requires system dependencies on Linux (installed with `--with-deps`)
- Does not execute user interactions (clicks, scrolls) - captures only initial page load

## Troubleshooting

### "Playwright not properly installed"

Install browser binaries:
```bash
go run github.com/playwright-community/playwright-go/cmd/playwright@latest install --with-deps
```

### Linux: Missing dependencies

The `--with-deps` flag should install system dependencies. If issues persist:
```bash
# Ubuntu/Debian
sudo apt-get install libnss3 libatk-bridge2.0-0 libdrm2 libxkbcommon0 libgbm1 libasound2

# Fedora/RHEL
sudo dnf install nss atk at-spi2-atk cups-libs libdrm libXcomposite libXdamage libXrandr mesa-libgbm alsa-lib
```

### Timeout errors

Increase timeout if pages are slow to load (future enhancement - currently hardcoded to 30s).

## License

MIT

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
