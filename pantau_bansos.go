package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

const (
	pantauImageFile = "pantau-bansos-image.png"
	pantauImageURL  = "https://raw.githubusercontent.com/jamaleko/tekuna/main/pantau-bansos-image.png"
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

	req, err := http.NewRequest(
		http.MethodPost,
		"https://api.groq.com/openai/v1/chat/completions",
		bytes.NewReader(body),
	)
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

	title := pantauBansosFirstLine(
		extractPantauSection(article, "JUDUL ARTIKEL:"),
	)
	if title == "" {
		return errors.New("hasil AI tidak memiliki JUDUL ARTIKEL")
	}

	content := extractPantauSection(article, "ISI ARTIKEL (HTML):")
	if strings.TrimSpace(content) == "" {
		return errors.New("hasil AI tidak memiliki ISI ARTIKEL (HTML)")
	}

	// Menentukan tulisan kategori dari keyword dan judul.
	category := pantauBansosCategory(keyword, title)

	// Membuat gambar PNG langsung menggunakan Go.
	if err := createPantauBansosImage(category, pantauImageFile); err != nil {
		return fmt.Errorf("gagal membuat gambar kategori: %w", err)
	}

	output := pantauBansosBlock("JUDUL ARTIKEL", title)
	output += pantauBansosBlock("SEO TITLE", pantauBansosFirstLine(extractPantauSection(article, "SEO TITLE:")))
	output += pantauBansosBlock("META DESCRIPTION", pantauBansosFirstLine(extractPantauSection(article, "META DESCRIPTION:")))
	output += pantauBansosBlock("FOCUS KEYPHRASE", pantauBansosFirstLine(extractPantauSection(article, "FOCUS KEYPHRASE:")))
	output += pantauBansosBlock("SEO SLUG", pantauBansosFirstLine(extractPantauSection(article, "SEO SLUG:")))
	output += pantauBansosBlock("LINK GAMBAR", pantauImageURL)
	output += pantauBansosBlock("LINK SUMBER", "https://kemensos.go.id/")
	output += pantauBansosBlock("ISI ARTIKEL (HTML)", content)

	if err := os.WriteFile("pantau-bansos-draft.txt", []byte(output), 0644); err != nil {
		return fmt.Errorf("gagal menyimpan TXT: %w", err)
	}

	fmt.Println("Draft Pantau Bansos berhasil dibuat.")
	fmt.Println("Keyword:", keyword)
	fmt.Println("Judul:", title)
	fmt.Println("Kategori gambar:", category)
	fmt.Println("File gambar:", pantauImageFile)
	fmt.Println("URL gambar:", pantauImageURL)

	return nil
}

// Menentukan kategori berdasarkan keyword Bank Ide Artikel.
func pantauBansosCategory(keyword, title string) string {
	text := strings.ToLower(keyword + " " + title)

	switch {
	case strings.Contains(text, "pbi"),
		strings.Contains(text, "jkn"),
		strings.Contains(text, "bpjs kesehatan"):
		return "PBI JKN"

	case strings.Contains(text, "dtsen"):
		return "DTSEN"

	case strings.Contains(text, "desil"):
		return "DESIL BANSOS"

	case strings.Contains(text, "pencairan"),
		strings.Contains(text, "cair"),
		strings.Contains(text, "jadwal penyaluran"):
		return "PENCAIRAN BANSOS"

	case strings.Contains(text, "pkh"),
		strings.Contains(text, "program keluarga harapan"):
		return "PKH"

	case strings.Contains(text, "bpnt"),
		strings.Contains(text, "sembako"),
		strings.Contains(text, "bantuan pangan"):
		return "BPNT"

	case strings.Contains(text, "cek bansos"),
		strings.Contains(text, "cek penerima"),
		strings.Contains(text, "cara cek"),
		strings.Contains(text, "mengecek"),
		strings.Contains(text, "status penerima"):
		return "CEK BANSOS"

	default:
		return "CEK BANSOS"
	}
}

// Membuat PNG 1200 x 630 dengan tulisan kategori yang pasti benar.
func createPantauBansosImage(label, filename string) error {
	const width = 1200
	const height = 630

	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Latar belakang gradasi biru.
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			t := float64(x+y) / float64(width+height)

			r := uint8(12 + 12*t)
			g := uint8(48 + 35*t)
			b := uint8(105 + 65*t)

			img.SetRGBA(x, y, color.RGBA{
				R: r,
				G: g,
				B: b,
				A: 255,
			})
		}
	}

	// Garis dekoratif bagian atas dan bawah.
	drawPantauRect(img, 0, 0, width, 12, color.RGBA{R: 48, G: 190, B: 220, A: 255})
	drawPantauRect(img, 0, height-12, width, height, color.RGBA{R: 48, G: 190, B: 220, A: 255})

	// Garis pembatas dekoratif.
	drawPantauRect(img, 430, 190, 770, 198, color.RGBA{R: 100, G: 210, B: 230, A: 255})

	// Tulisan kategori.
	drawPantauText(img, label)

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := png.Encode(file, img); err != nil {
		return err
	}

	return nil
}

func drawPantauRect(img *image.RGBA, x1, y1, x2, y2 int, c color.RGBA) {
	for y := y1; y < y2; y++ {
		for x := x1; x < x2; x++ {
			if image.Pt(x, y).In(img.Bounds()) {
				img.SetRGBA(x, y, c)
			}
		}
	}
}

// Font bitmap 5x7 sehingga tidak membutuhkan font atau library tambahan.
var pantauFont = map[rune][]string{
	'A': {"01110", "10001", "10001", "11111", "10001", "10001", "10001"},
	'B': {"11110", "10001", "10001", "11110", "10001", "10001", "11110"},
	'C': {"01111", "10000", "10000", "10000", "10000", "10000", "01111"},
	'D': {"11110", "10001", "10001", "10001", "10001", "10001", "11110"},
	'E': {"11111", "10000", "10000", "11110", "10000", "10000", "11111"},
	'F': {"11111", "10000", "10000", "11110", "10000", "10000", "10000"},
	'G': {"01111", "10000", "10000", "10111", "10001", "10001", "01111"},
	'H': {"10001", "10001", "10001", "11111", "10001", "10001", "10001"},
	'I': {"11111", "00100", "00100", "00100", "00100", "00100", "11111"},
	'J': {"00111", "00010", "00010", "00010", "10010", "10010", "01100"},
	'K': {"10001", "10010", "10100", "11000", "10100", "10010", "10001"},
	'L': {"10000", "10000", "10000", "10000", "10000", "10000", "11111"},
	'M': {"10001", "11011", "10101", "10101", "10001", "10001", "10001"},
	'N': {"10001", "11001", "10101", "10011", "10001", "10001", "10001"},
	'O': {"01110", "10001", "10001", "10001", "10001", "10001", "01110"},
	'P': {"11110", "10001", "10001", "11110", "10000", "10000", "10000"},
	'Q': {"01110", "10001", "10001", "10001", "10101", "10010", "01101"},
	'R': {"11110", "10001", "10001", "11110", "10100", "10010", "10001"},
	'S': {"01111", "10000", "10000", "01110", "00001", "00001", "11110"},
	'T': {"11111", "00100", "00100", "00100", "00100", "00100", "00100"},
	'U': {"10001", "10001", "10001", "10001", "10001", "10001", "01110"},
	'V': {"10001", "10001", "10001", "10001", "10001", "01010", "00100"},
	'W': {"10001", "10001", "10001", "10101", "10101", "10101", "01010"},
	'X': {"10001", "10001", "01010", "00100", "01010", "10001", "10001"},
	'Y': {"10001", "10001", "01010", "00100", "00100", "00100", "00100"},
	'Z': {"11111", "00001", "00010", "00100", "01000", "10000", "11111"},
}

func drawPantauText(img *image.RGBA, text string) {
	const maxWidth = 1040
	const glyphWidth = 5
	const spacing = 1

	runes := []rune(strings.ToUpper(text))
	if len(runes) == 0 {
		return
	}

	scale := maxWidth / (len(runes) * (glyphWidth + spacing))
	if scale > 20 {
		scale = 20
	}
	if scale < 1 {
		scale = 1
	}

	totalWidth := len(runes) * (glyphWidth + spacing) * scale
	startX := (1200 - totalWidth) / 2
	startY := (630 - 7*scale) / 2 + 35

	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}

	for i, char := range runes {
		glyph, ok := pantauFont[char]
		if !ok {
			continue
		}

		offsetX := startX + i*(glyphWidth+spacing)*scale

		for row, line := range glyph {
			for col, bit := range line {
				if bit != '1' {
					continue
				}

				x1 := offsetX + col*scale
				y1 := startY + row*scale

				drawPantauRect(
					img,
					x1,
					y1,
					x1+scale,
					y1+scale,
					white,
				)
			}
		}
	}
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

// Memastikan import crypto/sha256 tetap tersedia untuk seed jika dibutuhkan.
var _ = sha256.Sum256
