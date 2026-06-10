package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

type result struct {
	URL        string            `json:"url"`
	Status     string            `json:"status"`
	StatusCode int               `json:"status_code"`
	Headers    map[string]string `json:"headers,omitempty"`
	Error      string            `json:"error,omitempty"`
}

func main() {
	jsonOut := flag.Bool("json", false, "Output as JSON")
	follow := flag.Bool("follow", false, "Follow redirects")
	timeout := flag.Duration("timeout", 15*time.Second, "Request timeout")
	flag.Parse()

	urls := flag.Args()
	if len(urls) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: header-fetch [flags] <url> [url...]")
		flag.PrintDefaults()
		os.Exit(1)
	}

	client := &http.Client{
		Timeout: *timeout,
	}
	if !*follow {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}

	var results []result

	for _, raw := range urls {
		if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
			raw = "https://" + raw
		}

		u, err := url.Parse(raw)
		if err != nil {
			r := result{URL: raw, Error: err.Error()}
			results = append(results, r)
			continue
		}

		req, err := http.NewRequest("GET", u.String(), nil)
		if err != nil {
			r := result{URL: raw, Error: err.Error()}
			results = append(results, r)
			continue
		}
		req.Header.Set("User-Agent", "header-fetch/1.0")

		resp, err := client.Do(req)
		if err != nil {
			r := result{URL: raw, Error: err.Error()}
			results = append(results, r)
			continue
		}
		// Read and discard body to allow connection reuse
		_ = resp.Body.Close()

		r := result{
			URL:        raw,
			Status:     resp.Status,
			StatusCode: resp.StatusCode,
			Headers:    map[string]string{},
		}
		for k, v := range resp.Header {
			r.Headers[k] = strings.Join(v, ", ")
		}
		results = append(results, r)
	}

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(results)
		return
	}

	for _, r := range results {
		fmt.Printf("\n%s
%s\n", r.URL, strings.Repeat("=", len(r.URL)))
		if r.Error != "" {
			fmt.Printf("Error: %s\n", r.Error)
			continue
		}
		fmt.Printf("Status: %s\n", r.Status)
		var keys []string
		for k := range r.Headers {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Printf("%s: %s\n", k, r.Headers[k])
		}
	}
}
