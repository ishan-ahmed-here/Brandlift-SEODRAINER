package api

import (
	"encoding/json"
	"net/http"

	"brandlift-seodrainer/pkg/database"
	"brandlift-seodrainer/services/worker"
)

// StartCrawlRequest represents the request to start a crawl.
type StartCrawlRequest struct {
	URL string `json:"url"`
}

// StartCrawlResponse represents the response from starting a crawl.
type StartCrawlResponse struct {
	CrawlID int `json:"crawl_id"`
}

// StartCrawlHandler handles the request to start a crawl.
func StartCrawlHandler(w http.ResponseWriter, r *http.Request) {
	var req StartCrawlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	crawl := database.CreateCrawl(req.URL)

	go func() {
		worker.StartCrawling(crawl)
	}()

	resp := StartCrawlResponse{CrawlID: crawl.ID}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
