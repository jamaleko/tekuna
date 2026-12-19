package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

type Keyword struct {
	Keyword     string `json:"keyword"`
	Volume      string `json:"monthly_searches"`
	Competition string `json:"competition"`
}

type ResearchResult struct {
	Status      string    `json:"status"`
	SourceFile  string    `json:"source_file"`
	Sheet       string    `json:"sheet"`
	GeneratedAt string    `json:"generated_at"`
	TotalRows   int       `json:"total_rows"`
	TotalRead   int       `json:"total_read"`
	Keywords    []Keyword `json:"keywords"`
}

func normalizeHeader(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))

	replacer := strings.NewReplacer(
		" ", "",
		".", "",
		",", "",
		"-", "",
		"_", "",
		"(", "",
		")", "",
		":", "",
		"/", "",
	)

	return replacer.Replace(value)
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
		fmt.Println("File XLSX tidak memiliki sheet.")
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
		fmt.Println("Header Keyword dan Avg. monthly searches tidak ditemukan.")
		fmt.Println("Periksa format ekspor Google Keyword Planner.")
		os.Exit(1)
	}

	keywords := make([]Keyword, 0, len(rows)-headerRow-1)

	for i := headerRow + 1; i < len(rows); i++ {
		row := rows[i]

		keyword := cellValue(row, keywordCol)

		if keyword == "" {
			continue
		}

		item := Keyword{
			Keyword:     keyword,
			Volume:      cellValue(row, volumeCol),
			Competition: cellValue(row, competitionCol),
		}

		keywords = append(keywords, item)
	}

	result := ResearchResult{
		Status:      "imported",
		SourceFile:  filepath.Base(inputFile),
		Sheet:       sheetName,
		GeneratedAt: time.Now().Format(time.RFC3339),
		TotalRows:   len(rows),
		TotalRead:   len(keywords),
		Keywords:    keywords,
	}

	output, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Printf("Gagal membuat JSON: %v\n", err)
		os.Exit(1)
	}

	outputPath := "results.json"

	if err := os.WriteFile(outputPath, output, 0644); err != nil {
		fmt.Printf("Gagal menyimpan hasil: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("================================")
	fmt.Println("KEYWORD XLSX IMPORT SELESAI")
	fmt.Println("================================")
	fmt.Printf("Sheet          : %s\n", sheetName)
	fmt.Printf("Total baris    : %d\n", len(rows))
	fmt.Printf("Keyword terbaca: %d\n", len(keywords))
	fmt.Printf("Hasil          : %s\n", outputPath)
}
