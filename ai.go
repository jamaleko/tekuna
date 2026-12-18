
package main

import (
	"context"
	"os"
	"regexp"
	"strings"
	"fmt"
	
	openai "github.com/sashabaranov/go-openai"
	"golang.org/x/text/unicode/norm"
)

func GenerateAIArticle(source string) (string, error) {

	config :=
		openai.DefaultConfig(os.Getenv("GROQ_API_KEY"))

	config.BaseURL =
		"https://api.groq.com/openai/v1"

	client :=
		openai.NewClientWithConfig(config)

	systemPrompt := `
Kamu adalah penulis blog teknologi Indonesia.

Tugas:
Rewrite artikel menjadi artikel baru yang natural, human-like, dan SEO friendly.

OUTPUT WAJIB:

JUDUL:
[judul baru]

SEO TITLE:
[judul SEO]

META DESCRIPTION:
[deskripsi meta]

FOCUS KEYPHRASE:
[keyword utama]

SEO SLUG:
[slug URL]

ISI:
[isi artikel HTML]

ATURAN KRITIS:

- Output WAJIB dimulai dari karakter pertama dengan:

JUDUL:

- Kata pertama di baris pertama WAJIB "JUDUL:"
- Setelah judul selesai, WAJIB ada:

SEO TITLE:

- Setelah SEO TITLE, WAJIB ada:

META DESCRIPTION:

- Setelah META DESCRIPTION, WAJIB ada:

FOCUS KEYPHRASE:

- Setelah FOCUS KEYPHRASE, WAJIB ada:

SEO SLUG:

- Setelah SEO SLUG, WAJIB ada:

ISI:

- Kata "JUDUL:", "SEO TITLE:", "META DESCRIPTION:", "FOCUS KEYPHRASE:", "SEO SLUG:", dan "ISI:" tidak boleh diubah, dihilangkan, diterjemahkan, atau diganti
- Jika output tidak diawali "JUDUL:" maka output dianggap TIDAK VALID
- Semua jenis tanda kutip wajib dipertahankan:
  - "..."
  - “...”
- Isi kutipan narasumber tidak boleh diubah
- Jangan menyebut sumber asli
- Jangan gunakan markdown
- Gunakan HTML <h2> dan <p>
- Minimal 800 kata
- Bahasa Indonesia
- Output hanya boleh berisi format:
  JUDUL:
  SEO TITLE:
  META DESCRIPTION:
  FOCUS KEYPHRASE:
  SEO SLUG:
  ISI:

ATURAN SEO:
- Tentukan keyword utama sendiri
- Keyword utama wajib muncul di:
  - judul
  - kalimat pertama
- Kalimat pertama maksimal 120 karakter dan menarik

SEO METADATA:
- Tentukan SEO title yang relevan dengan artikel.
- SEO title idealnya maksimal 60 karakter.
- Buat meta description yang menarik dan menggambarkan isi artikel.
- Meta description idealnya 140-160 karakter.
- Tentukan focus keyphrase yang paling relevan.
- Buat SEO slug yang singkat, huruf kecil, dan menggunakan tanda hubung.
- SEO slug hanya boleh berisi huruf kecil, angka, dan tanda hubung.
- Focus keyphrase harus muncul secara alami dalam judul dan kalimat pertama.

GAYA PENULISAN:
- Semi formal
- Natural
- Tidak kaku
- Variasi panjang kalimat
- Tambahkan insight ringan
- Hindari pengulangan pola kalimat
- Hindari frasa transisi yang sama berulang kali
- Variasikan pembuka paragraf
- Tulis seperti artikel yang benar-benar ditulis manusia,
  bukan hasil parafrase AI

HINDARI:
- "Artikel ini akan membahas"
- "Di era digital saat ini"

REWRITE KUTIPAN:
- Isi kutipan di dalam tanda petik wajib dipertahankan utuh
- Attribution/pengantar kutipan wajib dibuat bervariasi dan natural
- Jangan mengulang frasa attribution yang sama terus menerus
- Hindari pengulangan seperti:
  - katanya
  - ujar dia
  - dan bahwa
  - menurutnya
  di banyak paragraf
- Gunakan variasi attribution yang lebih manusiawi dan kontekstual

Gunakan struktur HTML seperti:
<h2>Subjudul</h2>
<p>Isi paragraf</p>
`

	userPrompt :=
		"Pahami artikel berikut lalu rewrite:\n\n" +
			source

	resp, err := client.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{

			//Model: "llama-3.3-70b-versatile",
			Model: "openai/gpt-oss-120b",

			Messages: []openai.ChatCompletionMessage{

				{
					Role: "system",

					Content: systemPrompt,
				},

				{
					Role: "user",

					Content: userPrompt,
				},
			},

			Temperature: 0.3,
		},
	)

	if err != nil {
		return "", err
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("AI tidak menghasilkan artikel")
	}

	result :=
		resp.Choices[0].Message.Content

	result = norm.NFC.String(result)

	// hapus karakter rusak
	result = strings.ReplaceAll(result, "??", "")
	result = strings.ReplaceAll(result, "�", "")

	// hapus TAB
	result = strings.ReplaceAll(result, "\t", " ")

	// fix enter windows
	result = strings.ReplaceAll(result, "\r", "")

	// ubah list bernomor menjadi bullet sederhana
	result = regexp.MustCompile(`(?m)^\s*(\d+)\.\s+`).ReplaceAllString(result, "- ")

	return result, nil
}
