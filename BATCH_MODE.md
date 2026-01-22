# Batch Mode Quick Start

## Create a domain list file

Create a file (e.g., `domains.txt`) with one URL per line:

```
https://example.com
https://b2b.altrarunning.com
https://myapp.com
# Add more domains here
```

## Run batch mode

```bash
# Basic batch processing
./bin/js-fetcher -f domains.txt -o ./output

# With verbose output (see all captured JS files)
./bin/js-fetcher -f domains.txt -o ./output -v

# With custom user agent
./bin/js-fetcher -f domains.txt -o ./output --user-agent "MyBot/1.0"
```

## Output structure

Files will be organized by domain:

```
output/
├── example.com/
│   ├── app.js
│   ├── bundle.js
│   └── vendor.js
├── b2b.altrarunning.com/
│   ├── main.js
│   └── chunk-123.js
└── myapp.com/
    └── script.js
```

## Example with real domains

```bash
# Create example file
cat > my_targets.txt << 'EOF'
https://example.com
https://www.google.com
EOF

# Run batch processing
./bin/js-fetcher -f my_targets.txt -o ./batch_results -v
```

## Domain Filtering (Always Enabled)

By default, JS Fetcher **only downloads JavaScript from the same domain and its subdomains**:

**Example with `https://b2b.altrarunning.com`:**
- ✅ Downloads: `altrarunning.com`, `*.altrarunning.com`
- ✅ Downloads: `b2b.altrarunning.com`, `api.altrarunning.com`, `cdn.altrarunning.com`
- ❌ Excludes: `cloudflare.com`, `googleapis.com`, `cdn.jsdelivr.net`

This behavior:
- Excludes third-party CDN scripts (Google Analytics, jQuery, etc.)
- Focuses on first-party code for security analysis
- Reduces noise from external libraries

## Notes

- Each domain is processed sequentially
- Failed domains won't stop the entire batch
- Summary shows success/fail counts at the end
- Comments (lines starting with #) are ignored
- Empty lines are ignored
- Domain filtering is always enabled (cannot be disabled)
