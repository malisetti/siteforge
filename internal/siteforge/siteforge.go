package siteforge

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/onpremlink/onpremlink/internal/parse"
	"github.com/onpremlink/onpremlink/internal/render"
)

// BuildOptions configures a static site build.
type BuildOptions struct {
	ContentDir   string
	OutDir       string
	TemplatesDir string
}

// Build parses content and writes HTML to outDir.
func Build(opts BuildOptions) error {
	pages, err := parse.WalkContent(opts.ContentDir)
	if err != nil {
		return fmt.Errorf("parse content: %w", err)
	}
	return render.Build(pages, opts.TemplatesDir, opts.OutDir)
}

// NewScaffold creates a markdown file for a new post or page.
func NewScaffold(kind, title, contentDir string) (string, error) {
	slug := slugify(title)
	now := time.Now().UTC().Format("2006-01-02")
	var relPath string
	var frontType string
	switch kind {
	case "post":
		frontType = "post"
		relPath = filepath.Join("posts", slug+".md")
	case "page":
		frontType = "page"
		relPath = filepath.Join("pages", slug+".md")
	default:
		return "", fmt.Errorf("unknown kind %q (use post or page)", kind)
	}
	full := filepath.Join(contentDir, relPath)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return "", err
	}
	if _, err := os.Stat(full); err == nil {
		return "", fmt.Errorf("file already exists: %s", full)
	}
	body := fmt.Sprintf(`---
title: %q
date: %q
type: %s
tags: []
---

# %s

Write your content here.
`, title, now, frontType, title)
	if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
		return "", err
	}
	return full, nil
}

func slugify(title string) string {
	s := strings.ToLower(strings.TrimSpace(title))
	re := regexp.MustCompile(`[^a-z0-9]+`)
	s = re.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}
