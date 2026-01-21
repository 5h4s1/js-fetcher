package crawler

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// Crawler handles the fetching of JavaScript files from URLs
type Crawler struct {
	UserAgent string
	Timeout   time.Duration
	Client    *http.Client
}

// CrawlOptions configures how the crawler operates
type CrawlOptions struct {
	Timeout      time.Duration
	UserAgent    string
	Verbose      bool
	FilterDomain bool // If true, only fetch JS from same domain/subdomains
}

// NewCrawler creates a new crawler instance
func NewCrawler() *Crawler {
	return &Crawler{
		UserAgent: "JSFetcher/1.0",
		Timeout:   30 * time.Second,
		Client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Crawl fetches the target URL and downloads discovered JavaScript files using Playwright
func (c *Crawler) Crawl(targetURL string, outputDir string, opts CrawlOptions) ([]string, error) {
	// Ensure output directory exists
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	fmt.Printf("Fetching %s...\n", targetURL)

	// Fetch JS URLs using Playwright headless browser
	if opts.Verbose {
		fmt.Println("Using headless browser for JavaScript detection")
	}

	jsURLs, err := FetchJSURLsPlaywright(targetURL, opts)
	if err != nil {
		return nil, err
	}

	if len(jsURLs) == 0 {
		return nil, nil
	}

	fmt.Printf("Found %d JavaScript files. Downloading...\n", len(jsURLs))

	// Download all discovered JS files
	return c.downloadJSFiles(jsURLs, outputDir)
}

// downloadJSFiles downloads a list of JavaScript URLs to the output directory
func (c *Crawler) downloadJSFiles(urls []string, outputDir string) ([]string, error) {
	var downloadedFiles []string

	for _, link := range urls {
		filename := path.Base(link)
		// Handle query parameters in filename (e.g., app.js?v=123)
		if idx := strings.Index(filename, "?"); idx != -1 {
			filename = filename[:idx]
		}
		if filename == "" || filename == "." || filename == "/" {
			filename = "script_" + fmt.Sprintf("%d", time.Now().UnixNano()) + ".js"
		}

		// Ensure unique filenames
		savePath := filepath.Join(outputDir, filename)
		if _, err := os.Stat(savePath); err == nil {
			// File exists, append timestamp
			ext := filepath.Ext(filename)
			name := strings.TrimSuffix(filename, ext)
			savePath = filepath.Join(outputDir, fmt.Sprintf("%s_%d%s", name, time.Now().UnixNano(), ext))
		}

		fmt.Printf("  Downloading %s -> %s\n", link, filepath.Base(savePath))
		if err := c.downloadFile(link, savePath); err != nil {
			fmt.Printf("    Failed: %v\n", err)
			continue
		}
		downloadedFiles = append(downloadedFiles, savePath)
	}

	return downloadedFiles, nil
}

// downloadFile downloads a single file from a URL to the destination path
func (c *Crawler) downloadFile(urlStr, destPath string) error {
	req, err := http.NewRequest("GET", urlStr, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", c.UserAgent)

	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	out, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}
