package parse

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
	"gopkg.in/yaml.v3"
)

// Parse walks contentDir and returns parsed posts and pages.
func Parse(contentDir string) ([]*Page, error) {
	var pages []*Page
	err := filepath.WalkDir(contentDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(strings.ToLower(path), ".md") {
			return nil
		}
		rel, err := filepath.Rel(contentDir, path)
		if err != nil {
			return err
		}
		page, err := parseFile(path, rel)
		if err != nil {
			return err
		}
		pages = append(pages, page)
		return nil
	})
	return pages, err
}

type frontMatter struct {
	Title string    `yaml:"title"`
	Date  time.Time `yaml:"date"`
	Tags  []string  `yaml:"tags"`
	Slug  string    `yaml:"slug"`
}

func parseFile(path, rel string) (*Page, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	body := data
	var fm frontMatter
	if bytes.HasPrefix(data, []byte("---\n")) {
		parts := bytes.SplitN(data, []byte("\n---\n"), 2)
		if len(parts) == 2 {
			if err := yaml.Unmarshal(parts[0][4:], &fm); err != nil {
				return nil, fmt.Errorf("%s: front matter: %w", path, err)
			}
			body = parts[1]
		}
	}
	kind := "page"
	if strings.HasPrefix(filepath.ToSlash(rel), "post/") || strings.Contains(filepath.ToSlash(rel), "/post/") {
		kind = "post"
	}
	slug := fm.Slug
	if slug == "" {
		slug = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	htmlBody, err := markdownToHTML(body)
	if err != nil {
		return nil, err
	}
	title := fm.Title
	if title == "" {
		title = slug
	}
	relPath := slug + ".html"
	if kind == "post" {
		relPath = filepath.Join("posts", slug+".html")
	}
	return &Page{
		Title:   title,
		Slug:    slug,
		Kind:    kind,
		Date:    fm.Date,
		Tags:    fm.Tags,
		Body:    htmlBody,
		RelPath: filepath.ToSlash(relPath),
	}, nil
}

func markdownToHTML(src []byte) (string, error) {
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(html.WithHardWraps()),
	)
	var buf bytes.Buffer
	if err := md.Convert(src, &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}
