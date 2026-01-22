package crawler

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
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
	Concurrency  int  // Number of concurrent downloads (default: 5)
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

	// Download all discovered JS files with concurrency
	return c.downloadJSFilesConcurrent(jsURLs, outputDir, opts.Concurrency, opts.Verbose)
}

// downloadJob represents a download task
type downloadJob struct {
	url       string
	outputDir string
}

// downloadResult represents the result of a download
type downloadResult struct {
	filePath string
	url      string
	err      error
}

// downloadJSFilesConcurrent downloads JavaScript files concurrently using a worker pool
func (c *Crawler) downloadJSFilesConcurrent(urls []string, outputDir string, concurrency int, verbose bool) ([]string, error) {
	if concurrency < 1 {
		concurrency = 1
	}

	// Create channels
	jobs := make(chan downloadJob, len(urls))
	results := make(chan downloadResult, len(urls))

	// Track filenames to avoid collisions
	var filenameMutex sync.Mutex
	usedFilenames := make(map[string]int)

	// Start worker pool
	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for job := range jobs {
				// Generate filename
				filename := path.Base(job.url)
				if idx := strings.Index(filename, "?"); idx != -1 {
					filename = filename[:idx]
				}
				if filename == "" || filename == "." || filename == "/" {
					filename = fmt.Sprintf("script_%d.js", time.Now().UnixNano())
				}

				// Ensure unique filename with mutex
				filenameMutex.Lock()
				savePath := filepath.Join(job.outputDir, filename)
				if count, exists := usedFilenames[filename]; exists {
					// Filename already used, append counter
					ext := filepath.Ext(filename)
					name := strings.TrimSuffix(filename, ext)
					savePath = filepath.Join(job.outputDir, fmt.Sprintf("%s_%d%s", name, count+1, ext))
					usedFilenames[filename] = count + 1
				} else {
					usedFilenames[filename] = 1
				}
				filenameMutex.Unlock()

				// Download the file
				if verbose {
					fmt.Printf("  [Worker %d] Downloading %s -> %s\n", workerID+1, job.url, filepath.Base(savePath))
				} else {
					fmt.Printf("  Downloading %s -> %s\n", job.url, filepath.Base(savePath))
				}

				err := c.downloadFile(job.url, savePath)
				if err != nil {
					fmt.Printf("    Failed: %v\n", err)
					results <- downloadResult{url: job.url, err: err}
				} else {
					results <- downloadResult{filePath: savePath, url: job.url, err: nil}
				}
			}
		}(i)
	}

	// Send jobs to workers
	for _, url := range urls {
		jobs <- downloadJob{url: url, outputDir: outputDir}
	}
	close(jobs)

	// Wait for all workers to finish
	wg.Wait()
	close(results)

	// Collect results
	var downloadedFiles []string
	successCount := 0
	failCount := 0

	for result := range results {
		if result.err == nil {
			downloadedFiles = append(downloadedFiles, result.filePath)
			successCount++
		} else {
			failCount++
		}
	}

	if verbose {
		fmt.Printf("\nDownload Summary: %d successful, %d failed\n", successCount, failCount)
	}

	return downloadedFiles, nil
}

// downloadJSFiles downloads a list of JavaScript URLs to the output directory (legacy sequential version)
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
