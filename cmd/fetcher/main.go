package main

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/yourusername/js-fetcher/internal/crawler"
)

var (
	// Command line flags
	outputDir        string
	userAgent        string
	verbose          bool
	inputFile        string
	concurrency      int
	batchConcurrency int

	// Version information
	version   = "2.5.0"
	buildDate = "2026-01-22"
)

var rootCmd = &cobra.Command{
	Use:   "js-fetcher [url]",
	Short: "JS Fetcher - Download JavaScript files from websites using headless browser",
	Long: `JS Fetcher is a CLI tool that uses a headless browser to capture ALL JavaScript files from a webpage,
including dynamically loaded scripts. It can be used standalone or as a companion tool to JS Secrets Scanner.

By default, only JavaScript from the same domain and its subdomains will be downloaded (excludes third-party CDN scripts).

Requires Playwright browser binaries. Install with:
  go run github.com/playwright-community/playwright-go/cmd/playwright@latest install --with-deps

Batch mode:
  Use -f to process multiple URLs from a file (one URL per line).
  Output will be organized into separate folders per domain.`,
	Version: version,
	Args:    cobra.MaximumNArgs(1),
	RunE:    runFetcher,
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&outputDir, "out", "o", "./downloaded_js", "Output directory for downloaded files")
	rootCmd.PersistentFlags().StringVarP(&userAgent, "user-agent", "u", "JSFetcher/1.0", "User-Agent string to use")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")
	rootCmd.PersistentFlags().IntVarP(&concurrency, "concurrency", "c", 5, "Number of concurrent downloads per URL (1-20)")
	rootCmd.PersistentFlags().IntVarP(&batchConcurrency, "batch-concurrency", "b", 3, "Number of URLs to process concurrently in batch mode (1-10)")
	rootCmd.Flags().StringVarP(&inputFile, "file", "f", "", "File containing list of URLs (one per line) for batch processing")
}

func runFetcher(cmd *cobra.Command, args []string) error {
	printBanner()

	// Check if using batch mode (input file)
	if inputFile != "" {
		return runBatchMode()
	}

	// Single URL mode - require URL argument
	if len(args) == 0 {
		return fmt.Errorf("URL argument required (or use -f for batch mode)")
	}

	// Normalize URL (add https:// if no protocol)
	targetURL := normalizeURL(args[0])
	return processSingleURL(targetURL, outputDir)
}

// runBatchMode processes multiple URLs from input file
func runBatchMode() error {
	// Read URLs from file
	urls, err := readURLsFromFile(inputFile)
	if err != nil {
		return fmt.Errorf("failed to read input file: %w", err)
	}

	if len(urls) == 0 {
		color.Yellow("⚠️  No URLs found in input file")
		return nil
	}

	color.Cyan("📋 Batch Mode: Processing %d URLs", len(urls))
	if batchConcurrency > 1 {
		color.Cyan("⚡ Batch Concurrency: %d URLs in parallel", batchConcurrency)
	}
	fmt.Println()

	// Resolve base output directory
	baseDir, err := filepath.Abs(outputDir)
	if err != nil {
		return fmt.Errorf("failed to resolve output directory: %w", err)
	}

	// Validate batch concurrency
	if batchConcurrency < 1 {
		batchConcurrency = 1
	}
	if batchConcurrency > 10 {
		batchConcurrency = 10
	}

	// Process URLs concurrently
	return runBatchModeConcurrent(urls, baseDir, batchConcurrency)
}

// batchURLJob represents a URL processing job
type batchURLJob struct {
	url       string
	index     int
	total     int
	outputDir string
}

// batchURLResult represents the result of processing a URL
type batchURLResult struct {
	url     string
	index   int
	success bool
	err     error
}

// runBatchModeConcurrent processes URLs concurrently with a worker pool
func runBatchModeConcurrent(urls []string, baseDir string, batchConcurrency int) error {
	// Create channels
	jobs := make(chan batchURLJob, len(urls))
	results := make(chan batchURLResult, len(urls))

	// Counters for progress
	var completed atomic.Int32
	var successCount atomic.Int32
	var failCount atomic.Int32

	// Start worker pool
	var wg sync.WaitGroup
	for i := 0; i < batchConcurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for job := range jobs {
				// Extract domain for folder naming
				domainDir, err := getDomainFolder(job.url, job.outputDir)
				if err != nil {
					color.Red("\n[%d/%d] ✗ Failed to parse URL %s: %v", job.index+1, job.total, job.url, err)
					results <- batchURLResult{url: job.url, index: job.index, success: false, err: err}
					completed.Add(1)
					failCount.Add(1)
					continue
				}

				// Show progress
				if batchConcurrency > 1 && verbose {
					color.Cyan("\n[Worker %d] [%d/%d] Processing: %s", workerID+1, job.index+1, job.total, job.url)
				} else {
					color.Cyan("\n[%d/%d] Processing: %s", job.index+1, job.total, job.url)
				}

				// Process this URL
				err = processSingleURL(job.url, domainDir)
				if err != nil {
					color.Red("  ✗ Failed: %v", err)
					results <- batchURLResult{url: job.url, index: job.index, success: false, err: err}
					failCount.Add(1)
				} else {
					results <- batchURLResult{url: job.url, index: job.index, success: true, err: nil}
					successCount.Add(1)
				}
				completed.Add(1)
			}
		}(i)
	}

	// Send jobs to workers
	for i, url := range urls {
		jobs <- batchURLJob{
			url:       url,
			index:     i,
			total:     len(urls),
			outputDir: baseDir,
		}
	}
	close(jobs)

	// Wait for all workers to finish
	wg.Wait()
	close(results)

	// Drain results channel
	for range results {
		// Results already processed in goroutines
	}

	// Summary
	fmt.Println()
	color.Cyan("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	color.Green("✓ Successfully processed: %d URLs", successCount.Load())
	if failCount.Load() > 0 {
		color.Red("✗ Failed: %d URLs", failCount.Load())
	}
	color.Cyan("📁 Output directory: %s", baseDir)

	return nil
}

// processSingleURL handles fetching JS for a single URL
func processSingleURL(targetURL, outputPath string) error {
	// Resolve output directory to absolute path
	absDir, err := filepath.Abs(outputPath)
	if err != nil {
		return fmt.Errorf("failed to resolve directory path: %w", err)
	}

	if inputFile == "" {
		// Only show these details in single URL mode
		color.Cyan("🔗 Target URL: %s", targetURL)
		color.Cyan("📁 Output Dir: %s", absDir)
		color.Cyan("🌐 Mode: Headless Browser (Playwright)")
		color.Cyan("🔒 Filter: Same domain and subdomains only (default)")
		fmt.Println()
	}

	c := crawler.NewCrawler()
	if userAgent != "" {
		c.UserAgent = userAgent
	}

	// Validate and set concurrency
	if concurrency < 1 {
		concurrency = 1
	}
	if concurrency > 20 {
		concurrency = 20
	}

	// Configure crawl options - domain filtering is always enabled
	opts := crawler.CrawlOptions{
		Timeout:      30 * time.Second,
		UserAgent:    userAgent,
		Verbose:      verbose,
		FilterDomain: true, // Always enable domain filtering
		Concurrency:  concurrency,
	}

	fmt.Printf("Fetching %s...\n", targetURL)
	files, err := c.Crawl(targetURL, absDir, opts)
	if err != nil {
		return fmt.Errorf("crawl failed: %w", err)
	}

	if len(files) == 0 {
		color.Yellow("  ⚠️  No JavaScript files found to download")
		return nil
	}

	color.Green("  ✓ Successfully downloaded %d files to %s", len(files), absDir)
	return nil
}

// normalizeURL adds https:// prefix if the URL doesn't have a protocol
func normalizeURL(rawURL string) string {
	// Trim whitespace
	rawURL = strings.TrimSpace(rawURL)

	// Check if URL already has a protocol (http:// or https://)
	if strings.HasPrefix(rawURL, "http://") || strings.HasPrefix(rawURL, "https://") {
		return rawURL
	}

	// Add https:// prefix
	return "https://" + rawURL
}

// readURLsFromFile reads URLs from a file (one per line)
func readURLsFromFile(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var urls []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Normalize URL (add https:// if no protocol)
		normalizedURL := normalizeURL(line)
		urls = append(urls, normalizedURL)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return urls, nil
}

// getDomainFolder creates a domain-based folder path
func getDomainFolder(targetURL, baseDir string) (string, error) {
	parsed, err := url.Parse(targetURL)
	if err != nil {
		return "", err
	}

	hostname := parsed.Hostname()
	if hostname == "" {
		return "", fmt.Errorf("invalid URL: no hostname")
	}

	// Use hostname as folder name
	// Example: https://b2b.altrarunning.com -> baseDir/b2b.altrarunning.com
	domainFolder := filepath.Join(baseDir, hostname)

	return domainFolder, nil
}

func printBanner() {
	banner := `
    ___  _____   ______    _       _
   |_  |/  ___|  |  ___|  | |     | |
     | |\ '--.   | |_ ___ | |_ ___| |__   ___ _ __
     | | '--. \  |  _/ _ \| __/ __| '_ \ / _ \ '__|
 /\__/ /\__/ /  | ||  __/| || (__| | | |  __/ |
 \____/\____/   \_| \___| \__\___|_| |_|\___|_|

   JS Fetcher - Download JS for Scanning
`
	color.Cyan(banner)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		color.Red("Error: %v", err)
		os.Exit(1)
	}
}
