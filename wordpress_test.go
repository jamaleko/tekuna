
package main

import (
	"io"
	"testing"
)

func TestWordPressConnection(t *testing.T) {
	wp, err := NewWPClient()
	if err != nil {
		t.Fatal(err)
	}

	resp, err := wp.request(
		"GET",
		"/wp-json/wp/v2/users/me",
		nil,
		"",
	)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	t.Logf("HTTP Status: %s", resp.Status)
	t.Logf("WordPress Response: %s", string(body))

	if resp.StatusCode != 200 {
		t.Fatalf("Autentikasi gagal")
	}

	t.Log("Koneksi WordPress berhasil!")
}
