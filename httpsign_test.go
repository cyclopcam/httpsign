package httpsign

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestCanonicalizeSender(t *testing.T) {
	t.Run("with body", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "http://example.com/path?z=1&a=2#frag", strings.NewReader("body"))
		body := []byte("body")
		canonical := CanonicalizeSender(req, body)
		expected := "POST\n/path\na:2\nz:1\n\nfrag\nbody\n"
		if string(canonical) != expected {
			t.Errorf("Expected %q, got %q", expected, string(canonical))
		}
	})

	t.Run("without body", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "http://example.com/path#frag", nil)
		canonical := CanonicalizeSender(req, nil)
		expected := "GET\n/path\n\nfrag\n\n"
		if string(canonical) != expected {
			t.Errorf("Expected %q, got %q", expected, string(canonical))
		}
	})
}

func TestCanonicalizeReceiver(t *testing.T) {
	t.Run("with body", func(t *testing.T) {
		req, _ := http.NewRequest("PUT", "http://example.com/path?b=3&c=4#frag", bytes.NewReader([]byte("test body")))
		canonical, err := CanonicalizeReceiver(req)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}
		expected := "PUT\n/path\nb:3\nc:4\n\nfrag\ntest body\n"
		if string(canonical) != expected {
			t.Errorf("Expected %q, got %q", expected, string(canonical))
		}
		// Verify body is replaced
		newBody, _ := io.ReadAll(req.Body)
		if string(newBody) != "test body" {
			t.Errorf("Body not properly replaced")
		}
	})

	t.Run("nil body", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "http://example.com/path", nil)
		canonical, err := CanonicalizeReceiver(req)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}
		expected := "GET\n/path\n\n\n\n"
		if string(canonical) != expected {
			t.Errorf("Expected %q, got %q", expected, string(canonical))
		}
	})
}
