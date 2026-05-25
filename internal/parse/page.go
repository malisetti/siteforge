package parse

import "time"

// Page is a parsed content item ready for rendering.
type Page struct {
	Title   string
	Slug    string
	Kind    string // "post" or "page"
	Date    time.Time
	Tags    []string
	Body    string // HTML body
	RelPath string // output path relative to site root, e.g. posts/hello.html
}
