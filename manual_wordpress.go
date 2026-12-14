
package main

import (
	"fmt"
	"math/rand"
	"os"
	"regexp"
	"strings"
)

const usedArticlesFile = "used_articles.txt"

func loadUsedArticles() (map[string]bool, error) {
	used := make(map[string]bool)

	data, err := os.ReadFile(usedArticlesFile)
	if err != nil {
		if os.IsNotExist(err) {
			return used, nil
		}
		return nil, err
	}

	for _, line := range strings.Split(string(data), "\n") {
		link := strings.TrimSpace(line)
		if link != "" {
			used[link] = true
		}
	}

	return used, nil
}

func GenerateManualWordPressDraft() error {
	fmt.Println("MENGAMBIL SUMBER BERITA...")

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
		//"https://www.space.com/feeds.xml",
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

	sitemapFeeds := []string{
		"https://www.kompas.com/sitemap-news-sains.xml",
	}

	for _, feed := range sitemapFeeds {
		sitemap, err := ParseSitemap(feed)
		if err != nil {
			fmt.Println("SITEMAP ERROR:", feed, err)
			continue
		}

		allItems = append(allItems, sitemap.URLs...)
	}

	priorityItems := FilterPriorityLinks(allItems)
	priorityItems = RemoveBlockedKeywords(priorityItems)

	// Hilangkan artikel yang pernah dibuat sebelumnya.
	var newItems []FeedItem
	seen := make(map[string]bool)

	for _, item := range priorityItems {
		link := strings.TrimSpace(item.Link)

		if link == "" || usedArticles[link] || seen[link] {
			continue
		}

		seen[link] = true
		newItems = append(newItems, item)
	}

	if len(newItems) == 0 {
	    fmt.Println("Tidak ada artikel baru; semua sumber sudah pernah dibuat atau tidak lolos filter")
	    return nil
	}

	fmt.Println("ARTIKEL BARU YANG TERSEDIA:", len(newItems))

	// Pilih satu artikel secara acak.
	item := newItems[rand.Intn(len(newItems))]

	fmt.Println("SUMBER TERPILIH:", item.Link)

	title, content, image, err := ScrapeArticle(item.Link)
	if err != nil {
		return fmt.Errorf("gagal mengambil artikel: %w", err)
	}

	if len(content) < 500 {
		return fmt.Errorf("konten artikel terlalu pendek")
	}

	fmt.Println("MENGIRIM ARTIKEL KE GROQ...")

	source := "Judul: " + title + "\n\n" + content

	rewrite, err := GenerateAIArticle(source)
	if err != nil {
		return fmt.Errorf("gagal rewrite artikel: %w", err)
	}

	rewrite = strings.ReplaceAll(rewrite, "“", `"`)
	rewrite = strings.ReplaceAll(rewrite, "”", `"`)

	re := regexp.MustCompile(`(?is)JUDUL\s*:\s*(.*?)\s*ISI\s*:\s*(.*)`)
	matches := re.FindStringSubmatch(rewrite)

	newTitle := title
	newContent := rewrite

	if len(matches) >= 3 {
		if parsedTitle := strings.TrimSpace(matches[1]); len(parsedTitle) >= 10 {
			newTitle = parsedTitle
		}

		if parsedContent := strings.TrimSpace(matches[2]); parsedContent != "" {
			newContent = parsedContent
		}
	}

	newContent = regexp.MustCompile(`(?im)^JUDUL\s*:.*$`).ReplaceAllString(newContent, "")
	newContent = regexp.MustCompile(`(?im)^ISI\s*:.*$`).ReplaceAllString(newContent, "")
	newContent = strings.TrimSpace(newContent)

	htmlContent := newContent

	if !strings.Contains(strings.ToLower(htmlContent), "<p") &&
		!strings.Contains(strings.ToLower(htmlContent), "<h2") &&
		!strings.Contains(strings.ToLower(htmlContent), "<h3") {

		var paragraphs []string

		for _, p := range strings.Split(htmlContent, "\n\n") {
			p = strings.TrimSpace(p)
			if p != "" {
				paragraphs = append(paragraphs, "<p>"+p+"</p>")
			}
		}

		htmlContent = strings.Join(paragraphs, "\n")
	}

	// Gabungkan seluruh informasi ke satu file TXT.
	var draft strings.Builder

	draft.WriteString("========================================\n")
	draft.WriteString("JUDUL ARTIKEL\n")
	draft.WriteString("========================================\n")
	draft.WriteString(newTitle + "\n\n")

	draft.WriteString("========================================\n")
	draft.WriteString("LINK GAMBAR\n")
	draft.WriteString("========================================\n")

	if image != "" {
		draft.WriteString(image + "\n\n")
	} else {
		draft.WriteString("Tidak ditemukan\n\n")
	}

	draft.WriteString("========================================\n")
	draft.WriteString("LINK SUMBER\n")
	draft.WriteString("========================================\n")
	draft.WriteString(item.Link + "\n\n")

	draft.WriteString("========================================\n")
	draft.WriteString("ISI ARTIKEL (HTML)\n")
	draft.WriteString("========================================\n\n")
	draft.WriteString(htmlContent)
	draft.WriteString("\n")

	err = os.WriteFile(
		"wordpress-draft.txt",
		[]byte(draft.String()),
		0644,
	)
	if err != nil {
		return fmt.Errorf("gagal menyimpan draft: %w", err)
	}

	// Catat sumber hanya setelah file draft berhasil dibuat.
	file, err := os.OpenFile(
		usedArticlesFile,
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0644,
	)
	if err != nil {
		return fmt.Errorf("draft dibuat, tetapi gagal membuka riwayat: %w", err)
	}

	_, writeErr := file.WriteString(item.Link + "\n")
	closeErr := file.Close()

	if writeErr != nil {
		return fmt.Errorf("draft dibuat, tetapi gagal menyimpan riwayat: %w", writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("draft dibuat, tetapi gagal menutup riwayat: %w", closeErr)
	}

	fmt.Println("--------------------------------")
	fmt.Println("DRAFT BERHASIL DIBUAT")
	fmt.Println("JUDUL:", newTitle)
	fmt.Println("GAMBAR:", image)
	fmt.Println("SUMBER:", item.Link)
	fmt.Println("FILE: wordpress-draft.txt")
	fmt.Println("SUMBER BERHASIL DICATAT")
	fmt.Println("--------------------------------")

	return nil
}
