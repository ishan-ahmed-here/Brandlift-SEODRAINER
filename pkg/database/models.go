package database

import "time"

// Crawl represents a crawl of a website.
type Crawl struct {
	ID        int       `json:"id"`
	URL       string    `json:"url"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}
