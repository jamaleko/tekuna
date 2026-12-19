package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// GeneratePantauBansosDraft adalah generator terpisah; prompt RSS tidak disentuh.
func GeneratePantauBansosDraft(keyword string) error {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return errors.New("keyword Pantau Bansos kosong")
	}

	apiKey := strings.TrimSpace(os.Getenv("GROQ_API_KEY"))
	if apiKey == "" {
		return errors.New("GROQ_API_KEY belum tersedia")
	}

	prompt := `Kamu adalah penulis artikel informatif untuk situs Pantau Bansos Indonesia.
Tulis artikel orisinal berbahasa Indonesia berdasarkan keyword berikut: "` + keyword + `".

Ketentuan:
- Artikel membantu pembaca memahami topik bantuan sosial secara jelas, praktis, dan tidak menyesatkan.
- Jangan mengarang nominal bantuan, jadwal pencairan, syarat, kuota, kebijakan, atau tanggal yang tidak dapat dipastikan.
- Jika topik menyangkut data atau aturan yang dapat berubah, jelaskan bahwa pembaca perlu memeriksa informasi terbaru melalui kanal resmi pemerintah.
- Gunakan sumber resmi yang relevan. Cantumkan tautan resmi Kemensos https://kemensos.go.id/ dan/atau Cek Bansos https://cekbansos.kemensos.go.id/ secara wajar di dalam isi artikel.
- Jangan mengaku sebagai pemerintah atau menjanjikan seseorang pasti menerima bantuan.
- Hindari pengulangan keyword berlebihan. Buat judul yang natural, meta description ringkas, dan slug sederhana.
- Isi artikel minimal sekitar 800 kata bila topiknya memungkinkan, dengan struktur HTML valid: <p>, <h2>, <h3>, <ul>, <li>, <strong>.
- Jangan memakai Markdown code fence. Jangan menambahkan teks di luar format keluaran.

Keluarkan tepat dengan format berikut:
JUDUL ARTIKEL:
(judul)

SEO TITLE:
(judul SEO)

META DESCRIPTION:
(deskripsi maksimal sekitar 155 karakter)

FOCUS KEYPHRASE:
(keyword utama)

SEO SLUG:
(slug)

ISI ARTIKEL (HTML):
(konten HTML lengkap)`

	payload := map[string]interface{}{
		"model": "openai/gpt-oss-120b",
		"messages": []map[string]string{
			{"role": "system", "content": "Kamu menulis artikel faktual, hati-hati, dan bermanfaat. Jangan mengarang informasi resmi."},
			{"role": "user", "content": prompt},
		},
		"temperature": 0.65,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, "https://api.groq.com/openai/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 180 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("request Groq gagal: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 8*1024*1024))
	if err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Groq HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(respBody, &result); err != nil {
		return fmt.Errorf("respons Groq tidak valid: %w", err)
	}

	if len(result.Choices) == 0 {
		return errors.New("Groq tidak mengembalikan artikel")
	}

	article := strings.TrimSpace(result.Choices[0].Message.Content)
	article = strings.TrimSpace(strings.TrimPrefix(article, "```html"))
	article = strings.TrimSpace(strings.TrimSuffix(article, "```"))
	article = strings.ReplaceAll(article, "\r\n", "\n")
	article = strings.ReplaceAll(article, "\r", "\n")

	title := pantauBansosFirstLine(extractPantauSection(article, "JUDUL ARTIKEL:"))
	if title == "" {
		return errors.New("hasil AI tidak memiliki JUDUL ARTIKEL")
	}

	if strings.TrimSpace(extractPantauSection(article, "ISI ARTIKEL (HTML):")) == "" {
		return errors.New("hasil AI tidak memiliki ISI ARTIKEL (HTML)")
	}

	// Seed berbeda berdasarkan keyword dan judul artikel.
	seedSource := strings.ToLower(keyword + "|" + title)
	seedHash := sha256.Sum256([]byte(seedSource))

	seed := int64(uint32(seedHash[0])<<24 |
		uint32(seedHash[1])<<16 |
		uint32(seedHash[2])<<8 |
		uint32(seedHash[3]))

	// Prompt gambar khusus: tanpa manusia dan lebih bervariasi.
	imagePrompt := "Create a unique editorial featured image illustrating this Indonesian social assistance information topic: " +
		title + ". " +
		"Understand the specific topic and choose relevant visual objects, props, and surroundings that represent it. " +
		"Use a creative editorial still-life or realistic environmental composition. " +
		"Vary the visual concept, camera angle, framing, lighting, background, and arrangement according to the article topic. " +
		"Use relevant objects such as generic paperwork without readable text, folders, cards, calendars, computers, data charts, envelopes, household necessities, or other topic-related objects only when relevant. " +
		"Do not repeatedly use the same generic document and checkmark composition. " +
		"ABSOLUTELY NO PEOPLE: no humans, persons, faces, heads, bodies, hands, arms, legs, silhouettes, crowds, portraits, or human reflections. " +
		"No human figures in the background. No text, no letters, no numbers, no logos, no watermark, no government emblems. " +
		"Professional high-quality editorial photography, landscape 16:9 composition."

	params := url.Values{}
	params.Set("width", "768")
	params.Set("height", "432")
	params.Set("seed", strconv.FormatInt(seed, 10))
	params.Set("nologo", "true")
	params.Set("safe", "true")

	imageURL := "https://image.pollinations.ai/prompt/" +
		url.PathEscape(imagePrompt) + "?" + params.Encode()

	output := pantauBansosBlock("JUDUL ARTIKEL", title)
	output += pantauBansosBlock("SEO TITLE", pantauBansosFirstLine(extractPantauSection(article, "SEO TITLE:")))
	output += pantauBansosBlock("META DESCRIPTION", pantauBansosFirstLine(extractPantauSection(article, "META DESCRIPTION:")))
	output += pantauBansosBlock("FOCUS KEYPHRASE", pantauBansosFirstLine(extractPantauSection(article, "FOCUS KEYPHRASE:")))
	output += pantauBansosBlock("SEO SLUG", pantauBansosFirstLine(extractPantauSection(article, "SEO SLUG:")))
	output += pantauBansosBlock("LINK GAMBAR", imageURL)
	output += pantauBansosBlock("LINK SUMBER", "https://kemensos.go.id/")
	output += pantauBansosBlock("ISI ARTIKEL (HTML)", extractPantauSection(article, "ISI ARTIKEL (HTML):"))

	if err := os.WriteFile("pantau-bansos-draft.txt", []byte(output), 0644); err != nil {
		return fmt.Errorf("gagal menyimpan TXT: %w", err)
	}

	fmt.Println("Draft Pantau Bansos berhasil dibuat untuk keyword:", keyword)
	return nil
}

func extractPantauSection(content, heading string) string {
	start := strings.Index(content, heading)
	if start < 0 {
		return ""
	}

	start += len(heading)
	rest := content[start:]

	headings := []string{
		"JUDUL ARTIKEL:",
		"SEO TITLE:",
		"META DESCRIPTION:",
		"FOCUS KEYPHRASE:",
		"SEO SLUG:",
		"ISI ARTIKEL (HTML):",
	}

	end := len(rest)

	for _, candidate := range headings {
		if candidate == heading {
			continue
		}

		if i := strings.Index(rest, candidate); i >= 0 && i < end {
			end = i
		}
	}

	return strings.TrimSpace(rest[:end])
}

func pantauBansosFirstLine(value string) string {
	lines := strings.Split(strings.TrimSpace(value), "\n")
	if len(lines) == 0 {
		return ""
	}

	return strings.TrimSpace(regexp.MustCompile(`\s+`).ReplaceAllString(lines[0], " "))
}

func pantauBansosBlock(label, content string) string {
	return "====================\n" + label + "\n====================\n" + strings.TrimSpace(content) + "\n\n"
}
