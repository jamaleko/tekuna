
package main

import (
	"fmt"
	"io"
	"net/http"
	"testing"
)

func TestWordPressConnection(t *testing.T) {
	url := "https://lkazex.web.id/"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		t.Fatal(err)
	}

	req.Header.Set(
		"User-Agent",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/150.0.0.0 Safari/537.36",
	)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	fmt.Println("HTTP STATUS:", resp.Status)
	fmt.Println("RESPONSE:", string(body[:min(len(body), 300)]))

	if resp.StatusCode != 200 {
		t.Fatalf("Website masih menolak permintaan")
	}
}
