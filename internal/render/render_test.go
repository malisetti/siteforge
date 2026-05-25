package render_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onpremlink/siteforge/internal/parse"
	"github.com/onpremlink/siteforge/internal/render"
)

func TestRenderEndToEnd(t *testing.T) {
	root := findModuleRoot(t)
	contentDir := filepath.Join(root, "content")
	templatesDir := filepath.Join(root, "templates")
	outDir := t.TempDir()

	pages, err := parse.Parse(contentDir)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(pages) == 0 {
		t.Fatal("expected at least one page")
	}

	site := render.SiteConfig{
		Title:        "Siteforge Test",
		BaseURL:      "https://example.com",
		ItemsPerPage: 10,
	}
	if err := render.Render(pages, outDir, templatesDir, site); err != nil {
		t.Fatalf("render: %v", err)
	}

	postHTML := filepath.Join(outDir, "posts", "hello.html")
	data, err := os.ReadFile(postHTML)
	if err != nil {
		t.Fatalf("read post: %v", err)
	}
	body := string(data)
	for _, want := range []string{"Hello World", "Welcome to", "siteforge"} {
		if !strings.Contains(body, want) {
			t.Errorf("post html missing %q:\n%s", want, body)
		}
	}

	indexHTML := filepath.Join(outDir, "index.html")
	data, err = os.ReadFile(indexHTML)
	if err != nil {
		t.Fatalf("read index: %v", err)
	}
	if !strings.Contains(string(data), "Hello World") {
		t.Errorf("index should list hello post")
	}

	tagHTML := filepath.Join(outDir, "tags", "hello.html")
	data, err = os.ReadFile(tagHTML)
	if err != nil {
		t.Fatalf("read tag page: %v", err)
	}
	if !strings.Contains(string(data), "Hello World") {
		t.Errorf("tag page should list hello post")
	}
}

func findModuleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
