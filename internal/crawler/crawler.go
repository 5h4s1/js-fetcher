package crawler

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Crawler handles the fetching of JavaScript files from URLs
type Crawler struct {
	UserAgent string
	Timeout   time.Duration
	Client    *http.Client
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

// Crawl fetches the target URL and downloads discovered JavaScript files
func (c *Crawler) Crawl(targetURL string, outputDir string) ([]string, error) {
	// Parse the target URL
	baseURL, err := url.Parse(targetURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	// Ensure output directory exists
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	fmt.Printf("Fetching %s...\n", targetURL)

	// Fetch the main page
	htmlContent, err := c.fetchContent(targetURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch URL: %w", err)
	}

	// Extract JS URLs
	jsLinks := c.extractJSLinks(htmlContent, baseURL)
	if len(jsLinks) == 0 {
		return nil, nil
	}

	fmt.Printf("Found %d JavaScript files. Downloading...\n", len(jsLinks))

	// Download each file
	var downloadedFiles []string
	for _, link := range jsLinks {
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

func (c *Crawler) fetchContent(urlStr string) (string, error) {
	req, err := http.NewRequest("GET", urlStr, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", c.UserAgent)

	resp, err := c.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

func (c *Crawler) extractJSLinks(html string, baseURL *url.URL) []string {
	// Simple regex to find <script src="...">
	// This is not perfect but works for standard HTML
	re := regexp.MustCompile(`<script[^>]+src=["']([^"']+)["']`)
	matches := re.FindAllStringSubmatch(html, -1)

	uniqueLinks := make(map[string]bool)
	var links []string

	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		src := match[1]

		// Resolve relative URLs
		fullURL, err := baseURL.Parse(src)
		if err != nil {
			continue
		}

		// Only keep .js files (optional, but good for filtering)
		// We might also want to keep everything if it's in a script tag
		// But usually we want actual .js files
		// if !strings.HasSuffix(fullURL.Path, ".js") { continue }

		u := fullURL.String()
		if !uniqueLinks[u] {
			uniqueLinks[u] = true
			links = append(links, u)
		}
	}

	return links
}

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
