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

func TestBlacklistSkipsExtensions(t *testing.T) {
	var buf bytes.Buffer
	ch := make(chan string)
	go run(ch, []string{"https://example.com/app.js", "https://example.com/index.html"})
	if err := WriteURLs(&buf, ch, mapset.NewThreadUnsafeSet("js"), false); err != nil {
		t.Fatalf("WriteURLs: %v", err)
	}
	if strings.Contains(buf.String(), "app.js") {
		t.Errorf("js was not filtered: %s", buf.String())
	}
	if !strings.Contains(buf.String(), "index.html") {
		t.Errorf("index.html was dropped: %s", buf.String())
	}
}

func TestBlacklistSkipsPathPrefix(t *testing.T) {
	var buf bytes.Buffer
	ch := make(chan string)
	go run(ch, []string{
		"https://example.com/admin",
		"https://example.com/admin/users",
		"https://example.com/administrator",
		"https://example.com/public",
	})
	if err := WriteURLs(&buf, ch, mapset.NewThreadUnsafeSet("/admin"), false); err != nil {
		t.Fatalf("WriteURLs: %v", err)
	}
	out := buf.String()
	if strings.Contains(out, "/admin\n") || strings.Contains(out, "/admin/users") {
		t.Errorf("path prefix was not filtered:\n%s", out)
	}
	if !strings.Contains(out, "/administrator") {
		t.Errorf("/administrator should survive /admin:\n%s", out)
	}
	if !strings.Contains(out, "/public") {
		t.Errorf("/public was dropped:\n%s", out)
	}
}

func TestBlacklistPathAppliesToJSON(t *testing.T) {
	var buf bytes.Buffer
	ch := make(chan string)
	go run(ch, []string{"https://example.com/api/v1/users", "https://example.com/app"})
	WriteURLsJSON(&buf, ch, mapset.NewThreadUnsafeSet("/api/v1"), false)
	if strings.Contains(buf.String(), "/api/v1") {
		t.Errorf("path prefix not filtered from JSON:\n%s", buf.String())
	}
	if !strings.Contains(buf.String(), "/app") {
		t.Errorf("/app was dropped:\n%s", buf.String())
	}
}
