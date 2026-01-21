package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/yourusername/js-fetcher/internal/crawler"
)

var (
	// Command line flags
	outputDir    string
	userAgent    string
	verbose      bool
	filterDomain bool

	// Version information
	version   = "2.1.0"
	buildDate = "2026-01-21"
)

var rootCmd = &cobra.Command{
	Use:   "js-fetcher [url]",
	Short: "JS Fetcher - Download JavaScript files from websites using headless browser",
	Long: `JS Fetcher is a CLI tool that uses a headless browser to capture ALL JavaScript files from a webpage,
including dynamically loaded scripts. It can be used standalone or as a companion tool to JS Secrets Scanner.

Requires Playwright browser binaries. Install with:
  go run github.com/playwright-community/playwright-go/cmd/playwright@latest install --with-deps`,
	Version: version,
	Args:    cobra.ExactArgs(1),
	RunE:    runFetcher,
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&outputDir, "out", "o", "./downloaded_js", "Output directory for downloaded files")
	rootCmd.PersistentFlags().StringVarP(&userAgent, "user-agent", "u", "JSFetcher/1.0", "User-Agent string to use")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")
	rootCmd.Flags().BoolVarP(&filterDomain, "filter-domain", "f", false, "Only download JS from same domain and its subdomains")
}

func runFetcher(cmd *cobra.Command, args []string) error {
	targetURL := args[0]

	printBanner()

	// Resolve output directory to absolute path
	absDir, err := filepath.Abs(outputDir)
	if err != nil {
		return fmt.Errorf("failed to resolve directory path: %w", err)
	}

	color.Cyan("🔗 Target URL: %s", targetURL)
	color.Cyan("📁 Output Dir: %s", absDir)
	color.Cyan("🌐 Mode: Headless Browser (Playwright)")
	if filterDomain {
		color.Cyan("🔒 Filter: Same domain and subdomains only")
	}
	fmt.Println()

	c := crawler.NewCrawler()
	if userAgent != "" {
		c.UserAgent = userAgent
	}

	// Configure crawl options
	opts := crawler.CrawlOptions{
		Timeout:      30 * time.Second,
		UserAgent:    userAgent,
		Verbose:      verbose,
		FilterDomain: filterDomain,
	}

	files, err := c.Crawl(targetURL, absDir, opts)
	if err != nil {
		return fmt.Errorf("crawl failed: %w", err)
	}

	if len(files) == 0 {
		color.Yellow("⚠️  No JavaScript files found to download")
		return nil
	}

	color.Green("\n✓ Successfully downloaded %d files to %s", len(files), absDir)
	return nil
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
