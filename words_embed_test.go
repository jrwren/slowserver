//go:build embedwords

package main

import (
	"bytes"
	"net/http/httptest"
	"os"
	"testing"
)

func TestEmbeddedWords(t *testing.T) {
	words, err := os.ReadFile("words")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())

	w := httptest.NewRecorder()
	slow(w, httptest.NewRequest("GET", "/slow?help=no&duration=1ms&delay=1ns", nil))
	if w.Body.Len() == 0 || !bytes.HasPrefix(words, w.Body.Bytes()) {
		t.Error("/slow did not stream the embedded word list")
	}

	w = httptest.NewRecorder()
	bodySlam(w, httptest.NewRequest("GET", "/slam/body?len=3", nil))
	if got, want := w.Body.Bytes(), words[:min(3, len(words))]; !bytes.Equal(got, want) {
		t.Errorf("/slam/body returned %q, want %q", got, want)
	}
}
