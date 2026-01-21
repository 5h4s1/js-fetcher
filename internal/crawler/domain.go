package crawler

import (
	"net/url"
	"strings"
)

// extractBaseDomain extracts the base domain from a URL
// Example: https://b2b.altrarunning.com -> altrarunning.com
// Example: https://api.test.example.co.uk -> example.co.uk
func extractBaseDomain(urlStr string) (string, error) {
	parsed, err := url.Parse(urlStr)
	if err != nil {
		return "", err
	}

	host := parsed.Hostname()
	if host == "" {
		return "", nil
	}

	// Split by dots
	parts := strings.Split(host, ".")

	// If only 1 part (localhost) or 2 parts (example.com), return as-is
	if len(parts) <= 2 {
		return host, nil
	}

	// Check for known two-part TLDs (co.uk, com.au, etc.)
	twoPartTLDs := map[string]bool{
		"co.uk": true, "com.au": true, "co.jp": true, "co.nz": true,
		"com.br": true, "com.cn": true, "com.hk": true, "com.sg": true,
		"com.tw": true, "co.za": true, "com.mx": true, "com.ar": true,
	}

	// Get last 2 parts
	lastTwo := strings.Join(parts[len(parts)-2:], ".")

	// If it's a known two-part TLD, take last 3 parts (example.co.uk)
	if twoPartTLDs[lastTwo] {
		if len(parts) >= 3 {
			return strings.Join(parts[len(parts)-3:], "."), nil
		}
		return host, nil
	}

	// Otherwise, take last 2 parts (example.com)
	return lastTwo, nil
}

// isSubdomainOf checks if checkURL belongs to baseDomain or its subdomains
// Example: api.example.com is subdomain of example.com -> true
// Example: example.com is subdomain of example.com -> true
// Example: evil.com is subdomain of example.com -> false
func isSubdomainOf(checkURL, baseDomain string) bool {
	parsed, err := url.Parse(checkURL)
	if err != nil {
		return false
	}

	host := parsed.Hostname()
	if host == "" {
		return false
	}

	// Exact match
	if host == baseDomain {
		return true
	}

	// Check if it's a subdomain (ends with .baseDomain)
	suffix := "." + baseDomain
	return strings.HasSuffix(host, suffix)
}

// shouldIncludeURL determines if a JS URL should be included based on domain filtering
func shouldIncludeURL(jsURL, targetURL string, filterDomain bool) bool {
	if !filterDomain {
		// No filtering - include all URLs
		return true
	}

	// Extract base domain from target URL
	baseDomain, err := extractBaseDomain(targetURL)
	if err != nil || baseDomain == "" {
		// If we can't parse, don't filter (include all)
		return true
	}

	// Check if JS URL is from the same domain or subdomain
	return isSubdomainOf(jsURL, baseDomain)
}
