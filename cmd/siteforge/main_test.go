package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onpremlink/onpremlink/internal/siteforge"
)

func TestBuildSubcommandEndToEnd(t *testing.T) {
	root := t.TempDir()
	content := filepath.Join(root, "content")
	templates := filepath.Join(root, "templates")
	out := filepath.Join(root, "dist")

	if err := os.MkdirAll(filepath.Join(content, "posts"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(templates, 0o755); err != nil {
		t.Fatal(err)
	}

	post := filepath.Join(content, "posts", "hello-world.md")
	if err := os.WriteFile(post, []byte(`---
title: Hello World
date: 2026-01-01
type: post
tags: [demo]
---

Welcome to siteforge.
`), 0o644); err != nil {
		t.Fatal(err)
	}

	for name, body := range map[string]string{
		"layout.html": `<!DOCTYPE html>
<html><head><title>{{.Page.Title}}</title></head>
<body>{{markdown .Page.Body}}</body></html>`,
		"post.html": `<!DOCTYPE html>
<html><head><title>{{.Page.Title}}</title></head>
<body><h1>{{.Page.Title}}</h1>{{markdown .Page.Body}}</body></html>`,
		"index.html": `<!DOCTYPE html>
<html><head><title>{{.Site.Title}}</title></head>
<body><h1>Posts</h1>{{range .Site.Posts}}<li>{{.Title}}</li>{{end}}</body></html>`,
	} {
		if err := os.WriteFile(filepath.Join(templates, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if code := runBuild([]string{
		"-content", content,
		"-out", out,
		"-templates", templates,
	}); code != 0 {
		t.Fatalf("runBuild exited %d", code)
	}

	indexHTML := filepath.Join(out, "index.html")
	postHTML := filepath.Join(out, "posts", "hello-world.html")
	for _, path := range []string{indexHTML, postHTML} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected output %s: %v", path, err)
		}
	}
	data, err := os.ReadFile(postHTML)
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	if !strings.Contains(html, "Hello World") || !strings.Contains(html, "Welcome to siteforge") {
		t.Fatalf("unexpected post HTML: %s", data)
	}

	// also exercise library entrypoint used by CLI
	if err := siteforge.Build(siteforge.BuildOptions{
		ContentDir: content, OutDir: out, TemplatesDir: templates,
	}); err != nil {
		t.Fatal(err)
	}
}
