package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"

	"github.com/beevik/etree"
)

// cleanTitle prepares a string for alphabetical comparison by removing articles and non-alphas
func cleanTitle(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	// Remove leading "the ", "a ", or "an "
	re := regexp.MustCompile(`^(the|a|an)\s+`)
	s = re.ReplaceAllString(s, "")
	// Strip non-alphanumeric characters for clean comparison
	reg := regexp.MustCompile(`[^a-z0-9]+`)
	return reg.ReplaceAllString(s, "")
}

func main() {
	komgaURL := os.Getenv("KOMGA_URL")
	if komgaURL == "" {
		komgaURL = "http://localhost:8080"
	}

	target, _ := url.Parse(komgaURL)
	proxy := httputil.NewSingleHostReverseProxy(target)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Only intercept the library list endpoint
		if strings.HasSuffix(r.URL.Path, "/opds/v1.2/libraries") {
			processLibraries(w, r, target)
			return
		}
		// Proxy everything else (auth, images, downloads) as-is
		proxy.ServeHTTP(w, r)
	})

	log.Printf("Komga-Proxy active. Forwarding to: %s", komgaURL)
	log.Printf("Listening on :9090")
	log.Fatal(http.ListenAndServe(":9090", nil))
}

func processLibraries(w http.ResponseWriter, r *http.Request, target *url.URL) {
	client := &http.Client{}
	req, _ := http.NewRequest("GET", target.String()+r.URL.Path, nil)

	// Copy over original headers (Authorization, User-Agent, etc.)
	for name, values := range r.Header {
		for _, value := range values {
			req.Header.Add(name, value)
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Error fetching from Komga: %v", err)
		http.Error(w, "Back-end server unreachable", 502)
		return
	}
	defer resp.Body.Close()

	doc := etree.NewDocument()
	if _, err := doc.ReadFrom(resp.Body); err != nil {
		log.Printf("XML Parse Error: %v", err)
		http.Error(w, "Failed to parse OPDS feed", 500)
		return
	}

	root := doc.Root()
	entries := root.SelectElements("entry")

	// Sort entries alphabetically by title using Smart Sort
	sort.Slice(entries, func(i, j int) bool {
		titleI := cleanTitle(entries[i].SelectElement("title").Text())
		titleJ := cleanTitle(entries[j].SelectElement("title").Text())
		return titleI < titleJ
	})

	// Clear and re-append sorted entries
	for _, e := range entries {
		root.RemoveChild(e)
		root.AddChild(e)
	}

	w.Header().Set("Content-Type", "application/atom+xml;profile=opds-catalog;kind=navigation")
	doc.WriteTo(w)
}
