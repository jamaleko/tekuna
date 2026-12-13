
package main

import (
	"io"
	"net/http"
	"testing"
)

func TestWordPressConnection(t *testing.T) {
	urls := []string{
		"https://lkazex.web.id/",
		"https://lkazex.web.id/wp-json/wp/v2/categories?search=Sains",
		"https://lkazex.web.id/wp-json/wp/v2/users/me",
	}

	for _, url := range urls {
		resp, err := http.Get(url)
		if err != nil {
			t.Logf("%s ERROR: %v", url, err)
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		t.Logf("URL: %s", url)
		t.Logf("STATUS: %s", resp.Status)
		t.Logf("RESPONSE: %s", string(body)[:min(len(body), 200)])
	}
}
