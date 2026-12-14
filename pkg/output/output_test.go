package output

import (
	"bytes"
	"strings"
	"testing"

	mapset "github.com/deckarep/golang-set/v2"
)

func run(ch chan string, urls []string) {
	for _, u := range urls {
		ch <- u
	}
	close(ch)
}

var endpointURLs = []string{
	"https://example.com/search?q=one",
	"https://example.com/search?q=two",
	"https://example.com/search?q=three",
	"https://example.com/login",
}

func TestTextRemovesDuplicateParameters(t *testing.T) {
	var buf bytes.Buffer
	ch := make(chan string)
	go run(ch, endpointURLs)
	if err := WriteURLs(&buf, ch, mapset.NewThreadUnsafeSet[string](), true); err != nil {
		t.Fatalf("WriteURLs: %v", err)
	}
	lines := strings.Fields(buf.String())
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2: %v", len(lines), lines)
	}
}

func TestJSONRemovesDuplicateParameters(t *testing.T) {
	var buf bytes.Buffer
	ch := make(chan string)
	go run(ch, endpointURLs)
	WriteURLsJSON(&buf, ch, mapset.NewThreadUnsafeSet[string](), true)
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("--fp had no effect on JSON output: got %d lines, want 2\n%s", len(lines), buf.String())
	}
	if !strings.Contains(lines[0], `"url":"https://example.com/search?q=one"`) {
		t.Errorf("first line = %s", lines[0])
	}
}

func TestJSONKeepsEveryURLWithoutFp(t *testing.T) {
	var buf bytes.Buffer
	ch := make(chan string)
	go run(ch, endpointURLs)
	WriteURLsJSON(&buf, ch, mapset.NewThreadUnsafeSet[string](), false)
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != len(endpointURLs) {
		t.Fatalf("got %d lines, want %d", len(lines), len(endpointURLs))
	}
}
