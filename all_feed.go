package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path"
	"strings"
	"time"
)

type AllFeedResult struct {
	Title  string `json:"title"`
	Link   string `json:"link"`
	Used   bool   `json:"used"`
	Status string `json:"status"`
}

type AllFeedOutput struct {
	GeneratedAt string          `json:"generated_at"`
	Total       int             `json:"total"`
	New         int             `json:"new"`
	Used        int             `json:"used"`
	Results     []AllFeedResult `json:"results"`
}

// GenerateAllFeed mengambil RSS dan sitemap memakai daftar sumber serta filter
// yang sama dengan GenerateManualWordPressDraft, tanpa scraping artikel atau AI.
func GenerateAllFeed() error {
	fmt.Println("MENGAMBIL SEMUA FEED (TANPA AI)...")

	usedArticles, err := loadUsedArticles()
	if err != nil {
		return fmt.Errorf("gagal membaca riwayat artikel: %w", err)
	}

	var allItems []FeedItem
	rssFeeds := []string{
		"https://inet.detik.com/rss",
		"https://dailysocial.id/feed",
		"https://www.antaranews.com/rss/tekno.xml",
		"https://www.nasa.gov/news-release/feed/",
		"https://feeds.arstechnica.com/arstechnica/science",
		"https://www.sciencedaily.com/rss/space_time.xml",
	}

	for _, feed := range rssFeeds {
		rss, err := ParseRSS(feed)
		if err != nil {
			fmt.Println("RSS ERROR:", feed, err)
			continue
		}
		allItems = append(allItems, rss.Channel.Item...)
	}

	sitemapFeeds := []string{"https://www.kompas.com/sitemap-news-sains.xml"}
	for _, feed := range sitemapFeeds {
		sitemap, err := ParseSitemap(feed)
		if err != nil {
			fmt.Println("SITEMAP ERROR:", feed, err)
			continue
		}
		allItems = append(allItems, sitemap.URLs...)
	}

	filtered := FilterPriorityLinks(allItems)
	filtered = RemoveBlockedKeywords(filtered)

	results := make([]AllFeedResult, 0, len(filtered))
	seen := make(map[string]bool)
	out := AllFeedOutput{GeneratedAt: time.Now().UTC().Format(time.RFC3339)}

	for _, item := range filtered {
		link := strings.TrimSpace(item.Link)
		if link == "" || seen[link] {
			continue
		}
		seen[link] = true

		title := strings.TrimSpace(item.Title)
		if title == "" {
			// Sitemap Kompas hanya menyediakan URL, bukan judul.
			if parsed, parseErr := url.Parse(link); parseErr == nil {
				slug := path.Base(strings.Trim(parsed.Path, "/"))
				slug = strings.ReplaceAll(slug, "-", " ")
				if slug != "." && slug != "/" && slug != "" {
					title = "Judul dari URL: " + slug
				} else {
					title = "Judul tidak tersedia di sitemap"
				}
			} else {
				title = "Judul tidak tersedia di sitemap"
			}
		}

		isUsed := usedArticles[link]
		status := "baru"
		if isUsed {
			status = "pernah diproses"
			out.Used++
		} else {
			out.New++
		}
		results = append(results, AllFeedResult{Title: title, Link: link, Used: isUsed, Status: status})
	}

	out.Results = results
	out.Total = len(results)
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return fmt.Errorf("gagal membuat JSON all-feed: %w", err)
	}
	if err := os.WriteFile("all-feed.json", data, 0644); err != nil {
		return fmt.Errorf("gagal menyimpan all-feed.json: %w", err)
	}

	fmt.Printf("ALL FEED SELESAI: %d total, %d baru, %d pernah diproses\n", out.Total, out.New, out.Used)
	return nil
}
