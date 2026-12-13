
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"mime"
	"net/http"
	//"net/url"
	"path"
	"regexp"
	"strings"
	"time"
  "os"
)

type WPClient struct {
	BaseURL  string
	Username string
	Password string
	Client   *http.Client
}

type WPCategory struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type WPMedia struct {
	ID  int    `json:"id"`
	URL string `json:"source_url"`
}

type WPPost struct {
    ID int `json:"id"`
    Content struct {
        Raw      string `json:"raw"`
        Rendered string `json:"rendered"`
    } `json:"content"`
}

func NewWPClient() (*WPClient, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(getEnv("WP_URL")), "/")
	username := strings.TrimSpace(getEnv("WP_USERNAME"))
	password := strings.ReplaceAll(strings.TrimSpace(getEnv("WP_APP_PASSWORD")), " ", "")

	if baseURL == "" || username == "" || password == "" {
		return nil, fmt.Errorf("WP_URL, WP_USERNAME, atau WP_APP_PASSWORD belum diatur")
	}

	return &WPClient{
		BaseURL:  baseURL,
		Username: username,
		Password: password,
		Client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}, nil
}

func getEnv(key string) string {
	// Mengambil environment variable.
	return strings.TrimSpace(os.Getenv(key))
}

func (wp *WPClient) request(method, endpoint string, body io.Reader, contentType string) (*http.Response, error) {
	req, err := http.NewRequest(method, wp.BaseURL+endpoint, body)
	if err != nil {
		return nil, err
	}

	req.SetBasicAuth(wp.Username, wp.Password)

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	return wp.Client.Do(req)
}

// Mencari kategori WordPress bernama Sains.
func (wp *WPClient) getSainsCategory() (int, error) {
	resp, err := wp.request(
		"GET",
		"/wp-json/wp/v2/categories?search=Sains&per_page=100",
		nil,
		"",
	)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("gagal mencari kategori: %s", string(body))
	}

	var categories []WPCategory
	if err := json.NewDecoder(resp.Body).Decode(&categories); err != nil {
		return 0, err
	}

	for _, category := range categories {
		if strings.EqualFold(strings.TrimSpace(category.Name), "Sains") {
			return category.ID, nil
		}
	}

	return 0, fmt.Errorf("kategori Sains belum ditemukan di WordPress")
}

// Mengecek apakah sumber artikel sudah pernah diterbitkan.
func (wp *WPClient) sourceAlreadyPosted(source string) (bool, error) {
    marker := "<!-- tekuna-source: " + source + " -->"

    for page := 1; page <= 100; page++ {
        endpoint := fmt.Sprintf(
            "/wp-json/wp/v2/posts?status=any&context=edit&per_page=100&page=%d",
            page,
        )

        resp, err := wp.request("GET", endpoint, nil, "")
        if err != nil {
            return false, err
        }

        if resp.StatusCode != http.StatusOK {
            body, _ := io.ReadAll(resp.Body)
            resp.Body.Close()
            return false, fmt.Errorf(
                "gagal memeriksa artikel WordPress: %s",
                string(body),
            )
        }

        var posts []WPPost
        err = json.NewDecoder(resp.Body).Decode(&posts)
        resp.Body.Close()

        if err != nil {
            return false, err
        }

        for _, post := range posts {
            if strings.Contains(post.Content.Raw, marker) ||
                strings.Contains(post.Content.Rendered, marker) {
                return true, nil
            }
        }

        if len(posts) < 100 {
            return false, nil
        }
    }

    return false, fmt.Errorf("terlalu banyak halaman artikel untuk diperiksa")
}

// Mengunggah gambar langsung ke WordPress Media Library.
func (wp *WPClient) uploadMedia(imageURL, title string) (int, error) {
	if imageURL == "" {
		return 0, fmt.Errorf("URL gambar kosong")
	}

	req, err := http.NewRequest("GET", imageURL, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := wp.Client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("gagal mengunduh gambar: HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}

	if len(data) == 0 {
		return 0, fmt.Errorf("gambar kosong")
	}

	ext := path.Ext(imageURL)
	if ext == "" || len(ext) > 6 {
		ext = ".jpg"
	}

	filename := createSlug(title) + ext
	contentType := mime.TypeByExtension(ext)

	if contentType == "" {
		contentType = http.DetectContentType(data)
	}

	uploadReq, err := http.NewRequest(
		"POST",
		wp.BaseURL+"/wp-json/wp/v2/media",
		bytes.NewReader(data),
	)
	if err != nil {
		return 0, err
	}

	uploadReq.SetBasicAuth(wp.Username, wp.Password)
	uploadReq.Header.Set("Content-Type", contentType)
	uploadReq.Header.Set("Content-Disposition", `attachment; filename="`+filename+`"`)

	uploadResp, err := wp.Client.Do(uploadReq)
	if err != nil {
		return 0, err
	}
	defer uploadResp.Body.Close()

	if uploadResp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(uploadResp.Body)
		return 0, fmt.Errorf("upload gambar gagal: %s", string(body))
	}

	var media WPMedia
	if err := json.NewDecoder(uploadResp.Body).Decode(&media); err != nil {
		return 0, err
	}

	if media.ID == 0 {
		return 0, fmt.Errorf("WordPress tidak mengembalikan ID gambar")
	}

	return media.ID, nil
}

// Mengirim artikel ke WordPress.
func (wp *WPClient) createPost(title, content, source string, mediaID, categoryID int) error {
	// Penanda sumber untuk pengecekan duplikat berikutnya.
	content += "\n\n<!-- tekuna-source: " + source + " -->"

	payload := map[string]interface{}{
		"title":          title,
		"content":        content,
		"status":         "publish",
		"categories":     []int{categoryID},
		"featured_media": mediaID,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := wp.request(
		"POST",
		"/wp-json/wp/v2/posts",
		bytes.NewReader(data),
		"application/json",
	)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("gagal menerbitkan artikel: %s", string(body))
	}

	var post map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&post); err != nil {
		return err
	}

	fmt.Println("WORDPRESS POST BERHASIL:", post["link"])
	return nil
}

// Fungsi utama auto-post WordPress.
func AutoPostWordPress() error {
	wp, err := NewWPClient()
	if err != nil {
		return err
	}

	categoryID, err := wp.getSainsCategory()
	if err != nil {
		return err
	}

	fmt.Println("Kategori Sains ditemukan:", categoryID)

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

	var availableItems []FeedItem

	for _, item := range priorityItems {
		if item.Link == "" {
			continue
		}

		exists, err := wp.sourceAlreadyPosted(item.Link)
		if err != nil {
			fmt.Println("CEK DUPLIKAT ERROR:", err)
			continue
		}

		if !exists {
			availableItems = append(availableItems, item)
		}
	}

	if len(availableItems) == 0 {
		return fmt.Errorf("semua artikel sudah pernah diposting atau tidak bisa diperiksa")
	}

	item := availableItems[rand.Intn(len(availableItems))]
	fmt.Println("WORDPRESS AUTO POST:", item.Title)

	title, content, image, err := ScrapeArticle(item.Link)
	if err != nil {
		return err
	}

	if len(content) < 500 {
		return fmt.Errorf("konten artikel terlalu pendek")
	}

	source := "Judul: " + title + "\n\n" + content

	rewrite, err := GenerateAIArticle(source)
	if err != nil {
		return err
	}

	rewrite = strings.ReplaceAll(rewrite, "“", `"`)
	rewrite = strings.ReplaceAll(rewrite, "”", `"`)

	re := regexp.MustCompile(`(?is)JUDUL\s*:\s*(.*?)\s*ISI\s*:\s*(.*)`)
	matches := re.FindStringSubmatch(rewrite)

	newTitle := title
	newContent := rewrite

	if len(matches) >= 3 {
		parsedTitle := strings.TrimSpace(matches[1])
		parsedContent := strings.TrimSpace(matches[2])

		if len(parsedTitle) >= 10 {
			newTitle = parsedTitle
		}

		if parsedContent != "" {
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

	// Upload gambar ke WordPress.
	mediaID := 0

	if image != "" {
		mediaID, err = wp.uploadMedia(image, newTitle)
		if err != nil {
			return fmt.Errorf("gagal upload gambar WordPress: %w", err)
		}
	} else {
		fmt.Println("PERINGATAN: artikel tidak memiliki gambar")
	}

	// Terbitkan artikel.
	err = wp.createPost(
		newTitle,
		htmlContent,
		item.Link,
		mediaID,
		categoryID,
	)
	if err != nil {
		return err
	}

	fmt.Println("JUDUL:", newTitle)
	fmt.Println("SUMBER:", item.Link)
	fmt.Println("SELESAI: artikel diterbitkan ke WordPress")

	return nil
}
