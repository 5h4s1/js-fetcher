# JS Fetcher

A lightweight CLI tool to download JavaScript files from websites for analysis.

## Features

- 🌐 Fetch JavaScript files from any webpage
- 📦 Automatically discovers all `<script src="...">` references
- 💾 Downloads files to a specified directory
- 🔗 Handles relative and absolute URLs
- ⚡ Fast and simple - uses standard Go libraries

## Installation

### Build from source

```bash
git clone https://github.com/yourusername/js-fetcher
cd js-fetcher
go build -o bin/js-fetcher ./cmd/fetcher
```

### Quick install

```bash
go install github.com/yourusername/js-fetcher/cmd/fetcher@latest
```

## Usage

Basic usage:

```bash
js-fetcher https://example.com
```

Specify output directory:

```bash
js-fetcher https://example.com -o /path/to/output
```

Custom user agent:

```bash
js-fetcher https://example.com --user-agent "MyBot/1.0"
```

### Options

- `-o, --out`: Output directory for downloaded files (default: `./downloaded_js`)
- `-u, --user-agent`: Custom User-Agent string (default: `JSFetcher/1.0`)
- `-v, --verbose`: Enable verbose output
- `--version`: Show version information
- `-h, --help`: Show help

## Example

```bash
$ js-fetcher https://example.com -o ./js_files

    ___  _____   ______    _       _               
   |_  |/  ___|  |  ___|  | |     | |              
     | |\ '--.   | |_ ___ | |_ ___| |__   ___ _ __ 
     | | '--. \  |  _/ _ \| __/ __| '_ \ / _ \ '__|
 /\__/ /\__/ /  | ||  __/| || (__| | | |  __/ |   
 \____/\____/   \_| \___| \__\___|_| |_|\___|_|   
                                                  
   JS Fetcher - Download JS for Scanning

🔗 Target URL: https://example.com
📁 Output Dir: /path/to/js_files

Fetching https://example.com...
Found 5 JavaScript files. Downloading...
  Downloading https://example.com/js/app.js -> app.js
  Downloading https://example.com/js/vendor.js -> vendor.js
  Downloading https://example.com/js/main.js -> main.js

✓ Successfully downloaded 3 files to /path/to/js_files
```

## Use Cases

- Download JavaScript files for security analysis
- Collect JS files before scanning with [JS Secrets Scanner](https://github.com/yourusername/js-secrets-scanner)
- Archive JavaScript assets from web applications
- Automated JS file collection for testing

## Companion Tool

This tool pairs well with **JS Secrets Scanner** - a tool that scans JavaScript files for sensitive information like API keys, passwords, and credentials using AI.

Workflow example:
```bash
# Step 1: Fetch JS files from a website
js-fetcher https://target-app.com -o ./downloaded

# Step 2: Scan the downloaded files for secrets
js-secrets-scanner -d ./downloaded
```

## Technical Details

- **Language**: Go 1.21+
- **Dependencies**: 
  - `github.com/spf13/cobra` - CLI framework
  - `github.com/fatih/color` - Colored output
- **Detection**: Uses regex to find `<script src="...">` tags
- **URL Resolution**: Properly handles relative and absolute URLs

## Limitations

- Currently only detects static `<script>` tags in HTML
- Does not execute JavaScript or handle dynamically loaded scripts
- Best suited for traditional server-rendered pages

For dynamic/SPA applications that load JS via JavaScript, consider using a headless browser-based solution.

## License

MIT

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
