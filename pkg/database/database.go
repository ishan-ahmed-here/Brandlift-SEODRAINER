package database

import (
	"sync"
	"time"
)

var (
	crawls = make(map[int]*Crawl)
	nextID = 1
	mu     sync.Mutex
)

// CreateCrawl creates a new crawl record in the database.
func CreateCrawl(url string) *Crawl {
	mu.Lock()
	defer mu.Unlock()

	crawl := &Crawl{
		ID:        nextID,
		URL:       url,
		Status:    "pending",
		CreatedAt: time.Now(),
	}
	crawls[nextID] = crawl
	nextID++
	return crawl
}
