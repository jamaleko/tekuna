
package main

import (
	"fmt"
	"math/rand"
	"os"
	"regexp"
	"strings"
)

func GenerateManualWordPressDraft() error {
	fmt.Println("MENGAMBIL SUMBER BERITA...")

	var allItems []FeedItem

	rssFeeds := []string{
		"https://inet.detik.com/rss",
		"https://dailysocial.id/feed",
		"https://www.antaranews.com/rss/tekno.xml",
		"https://www.nasa.gov/news-release/feed/",
		"https://www.space.com/feeds.xml",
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

	if len(priorityItems) == 0 {
		return fmt.Errorf("tidak ada artikel yang lolos filter")
	}

	fmt.Println("JUMLAH ARTIKEL LOLOS FILTER:", len(priorityItems))

	// Pilih artikel secara acak.
	item := priorityItems[rand.Intn(len(priorityItems))]

	fmt.Println("SUMBER TERPILIH:", item.Link)

	// Ambil isi artikel asli.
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

	// Pertahankan HTML dari hasil Groq.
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

	// Simpan isi artikel dalam HTML.
	err = os.WriteFile(
		"wordpress-content.html",
		[]byte(htmlContent),
		0644,
	)
	if err != nil {
		return err
	}

	// Buat ringkasan untuk GitHub Actions.
	markdown := "# Draft Artikel WordPress\n\n"
	markdown += "## Judul\n\n" + newTitle + "\n\n"
	markdown += "## Link Gambar\n\n"

	if image != "" {
		markdown += image + "\n\n"
	} else {
		markdown += "Tidak ditemukan\n\n"
	}

	markdown += "## Link Sumber\n\n" + item.Link + "\n\n"
	markdown += "## Isi Artikel (HTML)\n\n"
	markdown += "````html\n" + htmlContent + "\n````\n"

	err = os.WriteFile(
		"wordpress-draft.md",
		[]byte(markdown),
		0644,
	)
	if err != nil {
		return err
	}

	fmt.Println("--------------------------------")
	fmt.Println("DRAFT BERHASIL DIBUAT")
	fmt.Println("JUDUL:", newTitle)
	fmt.Println("GAMBAR:", image)
	fmt.Println("SUMBER:", item.Link)
	fmt.Println("FILE: wordpress-draft.md")
	fmt.Println("FILE: wordpress-content.html")
	fmt.Println("--------------------------------")

	return nil
}
