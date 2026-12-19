package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/xuri/excelize/v2"
)

type Keyword struct {
	Keyword     string `json:"keyword"`
	Volume      int    `json:"monthly_searches"`
	Competition string `json:"competition"`
	Category    string `json:"category"`
	Decision    string `json:"decision"`
	Reason      string `json:"reason"`
}

type ResearchResult struct {
	Status      string    `json:"status"`
	SourceFile  string    `json:"source_file"`
	Sheet       string    `json:"sheet"`
	GeneratedAt string    `json:"generated_at"`
	TotalRows   int       `json:"total_rows"`
	TotalRead   int       `json:"total_read"`
	Relevant    int       `json:"relevant"`
	Rejected    int       `json:"rejected"`
	Duplicates  int       `json:"duplicates"`
	NoVolume    int       `json:"no_volume"`
	Candidates  int       `json:"candidates"`
	Keywords    []Keyword `json:"keywords"`
}

var categories = map[string][]string{
	"Cek Bansos": {
		"cek bansos",
		"cara cek bansos",
		"cek penerima bansos",
		"cek penerima bantuan",
		"cek bantuan sosial",
		"nama penerima bansos",
		"nama tidak muncul",
		"tidak terdaftar bansos",
	},
	"DTSEN": {
		"dtsen",
		"data tunggal sosial ekonomi nasional",
		"data sosial ekonomi nasional",
	},
	"Desil": {
		"desil",
		"desil bansos",
		"desil 1",
		"desil 2",
		"desil 3",
		"desil 4",
		"desil 5",
		"desil 6",
		"desil 7",
		"desil 8",
		"desil 9",
		"desil 10",
	},
	"PKH": {
		"pkh",
		"program keluarga harapan",
		"bantuan pkh",
		"penerima pkh",
		"pencairan pkh",
	},
	"BPNT": {
		"bpnt",
		"bantuan pangan non tunai",
		"kartu sembako",
		"bantuan sembako",
		"penerima bpnt",
		"pencairan bpnt",
	},
	"PBI JKN": {
		"pbi jkn",
		"pbi",
		"bpjs gratis",
		"bpjs kesehatan gratis",
		"penerima pbi",
		"bantuan iuran",
	},
	"BLT": {
		"blt",
		"bantuan langsung tunai",
		"blt desa",
		"penerima blt",
	},
	"Perbaikan Data": {
		"perbaiki data bansos",
		"memperbaiki data bansos",
		"perbaikan data bansos",
		"ubah data bansos",
		"update data bansos",
		"usul bansos",
		"sanggah bansos",
		"nama tidak muncul",
		"data tidak sesuai",
	},
	"Pencairan": {
		"pencairan bansos",
		"jadwal pencairan",
		"tanggal pencairan",
		"bansos cair",
		"bansos kapan cair",
		"saldo bansos",
	},
}

var irrelevantWords = []string{
	"login",
	"password",
	"download apk",
	"mod apk",
	"game",
	"free fire",
	"mobile legends",
	"lowongan kerja",
	"loker",
	"rekrutmen",
	"film",
	"drama",
	"lagu",
	"mp3",
	"judi",
	"slot online",
}

func normalize(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))

	var result strings.Builder
	space := false

	for _, r := range value {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			result.WriteRune(r)
			space = false
		} else if !space {
			result.WriteRune(' ')
			space = true
		}
	}

	return strings.TrimSpace(result.String())
}

func normalizeHeader(value string) string {
	return strings.NewReplacer(
		" ", "",
		".", "",
		",", "",
		"-", "",
		"_", "",
		"(", "",
		")", "",
		":", "",
		"/", "",
	).Replace(strings.ToLower(strings.TrimSpace(value)))
}

// Menolak keyword yang diawali http, https, atau www.
// Spasi dan tab setelah kata tersebut juga dideteksi.
func isURLKeyword(keyword string) bool {
	normalized := strings.ToLower(strings.TrimSpace(keyword))

	prefixes := []string{
		"http ",
		"https ",
		"www ",
		"http\t",
		"https\t",
		"www\t",
	}

	for _, prefix := range prefixes {
		if strings.HasPrefix(normalized, prefix) {
			return true
		}
	}

	return false
}

func findColumn(headers []string, aliases []string) int {
	for i, header := range headers {
		normalized := normalizeHeader(header)

		for _, alias := range aliases {
			if normalized == normalizeHeader(alias) {
				return i
			}
		}
	}

	return -1
}

func findHeaderRow(rows [][]string) (int, int, int, int) {
	for rowIndex, row := range rows {
		if rowIndex > 50 {
			break
		}

		keywordCol := findColumn(row, []string{
			"Keyword",
			"Search term",
			"Search keyword",
		})

		volumeCol := findColumn(row, []string{
			"Avg. monthly searches",
			"Avg monthly searches",
			"Average monthly searches",
			"Monthly searches",
		})

		competitionCol := findColumn(row, []string{
			"Competition",
		})

		if keywordCol >= 0 && volumeCol >= 0 {
			return rowIndex, keywordCol, volumeCol, competitionCol
		}
	}

	return -1, -1, -1, -1
}

func cellValue(row []string, index int) string {
	if index < 0 || index >= len(row) {
		return ""
	}

	return strings.TrimSpace(row[index])
}

var nonDigitPattern = regexp.MustCompile(`[^0-9]`)

func parseVolume(value string) int {
	value = strings.TrimSpace(value)

	if value == "" || value == "-" {
		return 0
	}

	value = nonDigitPattern.ReplaceAllString(value, "")

	if value == "" {
		return 0
	}

	number, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}

	return number
}

func detectCategory(keyword string) string {
	normalized := normalize(keyword)

	for category, terms := range categories {
		for _, term := range terms {
			term = normalize(term)

			if normalized == term ||
				strings.Contains(normalized, term) {
				return category
			}
		}
	}

	return ""
}

func isIrrelevant(keyword string) bool {
	normalized := normalize(keyword)

	for _, word := range irrelevantWords {
		if strings.Contains(normalized, normalize(word)) {
			return true
		}
	}

	return false
}

func classify(keyword string, volume int, competition string) Keyword {
	result := Keyword{
		Keyword:     keyword,
		Volume:      volume,
		Competition: competition,
	}

	// Prioritas pertama: keyword URL langsung ditolak.
	if isURLKeyword(keyword) {
		result.Decision = "Ditolak"
		result.Reason = "Diawali kata http, https, atau www"
		return result
	}

	// Menolak keyword yang tidak berhubungan dengan bansos.
	if isIrrelevant(keyword) {
		result.Decision = "Ditolak"
		result.Reason = "Tidak relevan dengan Pantau Bansos"
		return result
	}

	// Mencari kategori berdasarkan kata kunci.
	category := detectCategory(keyword)

	if category == "" {
		result.Decision = "Ditolak"
		result.Reason = "Belum cocok dengan kategori Pantau Bansos"
		return result
	}

	result.Category = category

	// Volume kosong tidak otomatis dianggap nol pencarian.
	if volume <= 0 {
		result.Decision = "Perlu Pemeriksaan"
		result.Reason = "Volume pencarian kosong atau tidak tersedia"
		return result
	}

	result.Decision = "Kandidat"
	result.Reason = "Relevan dengan topik Pantau Bansos"

	return result
}

func main() {
	inputFile := os.Getenv("INPUT_FILE")

	if inputFile == "" {
		inputFile = "input.xlsx"
	}

	inputFile = filepath.Clean(inputFile)

	if _, err := os.Stat(inputFile); err != nil {
		fmt.Printf("File XLSX tidak ditemukan: %s\n", inputFile)
		os.Exit(1)
	}

	file, err := excelize.OpenFile(inputFile)
	if err != nil {
		fmt.Printf("Gagal membuka XLSX: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	sheets := file.GetSheetList()

	if len(sheets) == 0 {
		fmt.Println("File XLSX tidak memiliki sheet")
		os.Exit(1)
	}

	sheetName := sheets[0]

	rows, err := file.GetRows(sheetName)
	if err != nil {
		fmt.Printf("Gagal membaca sheet: %v\n", err)
		os.Exit(1)
	}

	headerRow, keywordCol, volumeCol, competitionCol :=
		findHeaderRow(rows)

	if headerRow < 0 {
		fmt.Println("Kolom Keyword dan Avg. monthly searches tidak ditemukan")
		os.Exit(1)
	}

	seen := make(map[string]bool)
	keywords := make([]Keyword, 0, len(rows))

	relevant := 0
	rejected := 0
	duplicates := 0
	noVolume := 0
	candidates := 0

	for i := headerRow + 1; i < len(rows); i++ {
		row := rows[i]

		name := cellValue(row, keywordCol)

		if name == "" {
			continue
		}

		key := normalize(name)

		if seen[key] {
			duplicates++
			continue
		}

		seen[key] = true

		volume := parseVolume(cellValue(row, volumeCol))
		competition := cellValue(row, competitionCol)

		item := classify(name, volume, competition)

		keywords = append(keywords, item)

		if item.Decision == "Ditolak" {
			rejected++
		} else {
			relevant++
		}

		if volume <= 0 {
			noVolume++
		}

		if item.Decision == "Kandidat" {
			candidates++
		}
	}

	// Kandidat ditampilkan lebih dahulu, kemudian diurutkan
	// berdasarkan volume pencarian tertinggi.
	sort.SliceStable(keywords, func(i, j int) bool {
		if keywords[i].Decision == "Kandidat" &&
			keywords[j].Decision != "Kandidat" {
			return true
		}

		if keywords[i].Decision != "Kandidat" &&
			keywords[j].Decision == "Kandidat" {
			return false
		}

		return keywords[i].Volume > keywords[j].Volume
	})

	result := ResearchResult{
		Status:      "completed",
		SourceFile:  filepath.Base(inputFile),
		Sheet:       sheetName,
		GeneratedAt: time.Now().Format(time.RFC3339),
		TotalRows:   len(rows),
		TotalRead:   len(keywords),
		Relevant:    relevant,
		Rejected:    rejected,
		Duplicates:  duplicates,
		NoVolume:    noVolume,
		Candidates:  candidates,
		Keywords:    keywords,
	}

	output, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Printf("Gagal membuat JSON: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile("results.json", output, 0644); err != nil {
		fmt.Printf("Gagal menyimpan JSON: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("================================")
	fmt.Println("RISET KEYWORD SELESAI")
	fmt.Println("================================")
	fmt.Printf("Sheet           : %s\n", sheetName)
	fmt.Printf("Total baris     : %d\n", len(rows))
	fmt.Printf("Keyword terbaca : %d\n", len(keywords))
	fmt.Printf("Relevan         : %d\n", relevant)
	fmt.Printf("Ditolak         : %d\n", rejected)
	fmt.Printf("Duplikat        : %d\n", duplicates)
	fmt.Printf("Tanpa volume    : %d\n", noVolume)
	fmt.Printf("Kandidat        : %d\n", candidates)
	fmt.Println("Hasil           : results.json")
}
