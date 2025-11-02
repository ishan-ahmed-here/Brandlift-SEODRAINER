package crawler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCrawl(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<html><body><a href="/a">a</a><a href="/b">b</a></body></html>`))
	}))
	defer server.Close()

	links, err := Crawl(server.URL)
	if err != nil {
		t.Fatalf("Crawl failed: %v", err)
	}

	if len(links) != 2 {
		t.Fatalf("expected 2 links, got %d", len(links))
	}

	if links[0] != "/a" {
		t.Errorf("expected link /a, got %s", links[0])
	}

	if links[1] != "/b" {
		t.Errorf("expected link /b, got %s", links[1])
	}
}
