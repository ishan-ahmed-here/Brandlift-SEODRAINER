package worker

import (
	"log"
	"net/url"

	"brandlift-seodrainer/pkg/database"
	"brandlift-seodrainer/services/crawler"
)

// StartCrawling starts the crawling process for a given URL.
func StartCrawling(crawl *database.Crawl) {
	log.Printf("Crawling %s...", crawl.URL)
	links, err := crawler.Crawl(crawl.URL)
	if err != nil {
		log.Printf("Failed to crawl %s: %v", crawl.URL, err)
		crawl.Status = "failed"
		return
	}
	crawl.Status = "completed"

	baseURL, err := url.Parse(crawl.URL)
	if err != nil {
		log.Printf("Failed to parse base URL %s: %v", crawl.URL, err)
		return
	}

	log.Printf("Found %d links on %s:", len(links), crawl.URL)
	for _, link := range links {
		absoluteURL := resolveURL(baseURL, link)
		log.Println(absoluteURL)
	}
}

func resolveURL(baseURL *url.URL, href string) string {
	uri, err := url.Parse(href)
	if err != nil {
		return ""
	}
	return baseURL.ResolveReference(uri).String()
}
