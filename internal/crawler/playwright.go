package crawler

import (
	"fmt"
	"sync"
	"time"

	"github.com/playwright-community/playwright-go"
)

// FetchJSURLsPlaywright uses a headless browser to capture all JavaScript URLs
// including dynamically loaded scripts. It intercepts network requests to find
// all scripts that the browser loads.
func FetchJSURLsPlaywright(url string, opts CrawlOptions) ([]string, error) {
	// Launch Playwright
	pw, err := playwright.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to start playwright: %w", err)
	}
	defer pw.Stop()

	// Launch Chromium in headless mode
	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(true),
		Timeout:  playwright.Float(float64(opts.Timeout.Milliseconds())),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to launch browser: %w", err)
	}
	defer browser.Close()

	// Create context with custom user agent
	context, err := browser.NewContext(playwright.BrowserNewContextOptions{
		UserAgent: playwright.String(opts.UserAgent),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create browser context: %w", err)
	}

	page, err := context.NewPage()
	if err != nil {
		return nil, fmt.Errorf("failed to create page: %w", err)
	}

	// Track JS URLs via network interception
	jsURLs := make(map[string]bool)
	var mu sync.Mutex

	// Set up request interceptor
	page.On("request", func(request playwright.Request) {
		// Filter for JavaScript resources
		if request.ResourceType() == "script" {
			jsURL := request.URL()

			// Apply domain filtering if enabled
			if shouldIncludeURL(jsURL, url, opts.FilterDomain) {
				mu.Lock()
				jsURLs[jsURL] = true
				mu.Unlock()

				if opts.Verbose {
					fmt.Printf("  Captured JS: %s\n", jsURL)
				}
			} else if opts.Verbose {
				fmt.Printf("  Skipped (different domain): %s\n", jsURL)
			}
		}
	})

	// Navigate and wait for network idle
	if opts.Verbose {
		fmt.Printf("Navigating to %s with headless browser...\n", url)
	}

	_, err = page.Goto(url, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateNetworkidle,
		Timeout:   playwright.Float(float64(opts.Timeout.Milliseconds())),
	})
	if err != nil {
		return nil, fmt.Errorf("navigation failed: %w", err)
	}

	// Wait additional time for late-loading scripts
	// Some SPAs load chunks after initial page load
	time.Sleep(2 * time.Second)

	if opts.Verbose {
		fmt.Printf("Captured %d JavaScript URLs from network traffic\n", len(jsURLs))
	}

	// Convert map to slice
	result := make([]string, 0, len(jsURLs))
	for jsURL := range jsURLs {
		result = append(result, jsURL)
	}

	return result, nil
}
