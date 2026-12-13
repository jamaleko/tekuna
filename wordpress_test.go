
package main

import (
	"net/http"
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

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Autentikasi gagal. Status: %s", resp.Status)
	}

	t.Log("Koneksi dan autentikasi WordPress berhasil!")
}
