package render

import (
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/onpremlink/siteforge/internal/parse"
)

// SiteConfig holds site-wide render settings.
type SiteConfig struct {
	Title        string
	BaseURL      string
	ItemsPerPage int
}

type pageView struct {
	Title   string
	Slug    string
	Kind    string
	Date    string
	Tags    []string
	Body    template.HTML
	RelPath string
	URL     string
}

type indexView struct {
	Site       SiteConfig
	Posts      []pageView
	PageNum    int
	TotalPages int
	PrevURL    string
	NextURL    string
}

type tagView struct {
	Site  SiteConfig
	Tag   string
	Posts []pageView
}

// Render writes HTML for all pages, a paginated index, and per-tag listings.
func Render(pages []*parse.Page, outDir, templatesDir string, site SiteConfig) error {
	if site.ItemsPerPage <= 0 {
		site.ItemsPerPage = 10
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	tmpl, err := loadTemplates(templatesDir)
	if err != nil {
		return err
	}
	views := make([]pageView, 0, len(pages))
	for _, p := range pages {
		views = append(views, toView(p, site))
	}
	for _, p := range pages {
		v := toView(p, site)
		var name string
		switch p.Kind {
		case "post":
			name = "post.html"
		default:
			name = "page.html"
		}
		outPath := filepath.Join(outDir, filepath.FromSlash(p.RelPath))
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			return err
		}
		if err := renderTemplate(tmpl, name, outPath, v); err != nil {
			return err
		}
	}
	posts := filterPosts(views)
	if err := renderIndex(tmpl, outDir, site, posts); err != nil {
		return err
	}
	if err := renderTags(tmpl, outDir, site, posts); err != nil {
		return err
	}
	return nil
}

func toView(p *parse.Page, site SiteConfig) pageView {
	date := ""
	if !p.Date.IsZero() {
		date = p.Date.Format("2006-01-02")
	}
	url := joinURL(site.BaseURL, p.RelPath)
	return pageView{
		Title:   p.Title,
		Slug:    p.Slug,
		Kind:    p.Kind,
		Date:    date,
		Tags:    p.Tags,
		Body:    template.HTML(p.Body),
		RelPath: p.RelPath,
		URL:     url,
	}
}

func filterPosts(views []pageView) []pageView {
	var posts []pageView
	for _, v := range views {
		if v.Kind == "post" {
			posts = append(posts, v)
		}
	}
	sort.Slice(posts, func(i, j int) bool {
		return posts[i].Date > posts[j].Date
	})
	return posts
}

func loadTemplates(dir string) (*template.Template, error) {
	return template.ParseGlob(filepath.Join(dir, "*.html"))
}

func renderTemplate(tmpl *template.Template, name, outPath string, data any) error {
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()
	return tmpl.ExecuteTemplate(f, name, data)
}

func renderIndex(tmpl *template.Template, outDir string, site SiteConfig, posts []pageView) error {
	total := len(posts)
	if total == 0 {
		total = 1
	}
	totalPages := (len(posts) + site.ItemsPerPage - 1) / site.ItemsPerPage
	if totalPages == 0 {
		totalPages = 1
	}
	for page := 1; page <= totalPages; page++ {
		start := (page - 1) * site.ItemsPerPage
		end := start + site.ItemsPerPage
		if end > len(posts) {
			end = len(posts)
		}
		slice := posts[start:end]
		prev := ""
		next := ""
		if page > 1 {
			prev = indexURL(page-1, site.BaseURL)
		}
		if page < totalPages {
			next = indexURL(page+1, site.BaseURL)
		}
		data := indexView{
			Site:       site,
			Posts:      slice,
			PageNum:    page,
			TotalPages: totalPages,
			PrevURL:    prev,
			NextURL:    next,
		}
		name := "index.html"
		if page > 1 {
			name = filepath.Join(outDir, fmt.Sprintf("index-%d.html", page))
			if err := renderTemplate(tmpl, "index.html", name, data); err != nil {
				return err
			}
			continue
		}
		if err := renderTemplate(tmpl, "index.html", filepath.Join(outDir, "index.html"), data); err != nil {
			return err
		}
	}
	return nil
}

func indexURL(page int, base string) string {
	if page <= 1 {
		return joinURL(base, "index.html")
	}
	return joinURL(base, fmt.Sprintf("index-%d.html", page))
}

func renderTags(tmpl *template.Template, outDir string, site SiteConfig, posts []pageView) error {
	tagDir := filepath.Join(outDir, "tags")
	if err := os.MkdirAll(tagDir, 0o755); err != nil {
		return err
	}
	byTag := map[string][]pageView{}
	for _, p := range posts {
		for _, t := range p.Tags {
			tag := strings.TrimSpace(t)
			if tag == "" {
				continue
			}
			byTag[tag] = append(byTag[tag], p)
		}
	}
	tags := make([]string, 0, len(byTag))
	for t := range byTag {
		tags = append(tags, t)
	}
	sort.Strings(tags)
	for _, tag := range tags {
		safe := slugify(tag)
		data := tagView{Site: site, Tag: tag, Posts: byTag[tag]}
		out := filepath.Join(tagDir, safe+".html")
		if err := renderTemplate(tmpl, "tag.html", out, data); err != nil {
			return err
		}
	}
	return nil
}

func joinURL(base, path string) string {
	base = strings.TrimSuffix(base, "/")
	path = strings.TrimPrefix(path, "/")
	if base == "" {
		return "/" + path
	}
	return base + "/" + path
}

func slugify(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else if r == ' ' || r == '-' || r == '_' {
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "tag"
	}
	return out
}
