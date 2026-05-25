package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/onpremlink/onpremlink/internal/siteforge"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}
	switch os.Args[1] {
	case "build":
		os.Exit(runBuild(os.Args[2:]))
	case "serve":
		os.Exit(runServe(os.Args[2:]))
	case "new":
		os.Exit(runNew(os.Args[2:]))
	case "-h", "--help", "help":
		printUsage()
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `siteforge — static site generator v0.1.0

Usage:
  siteforge build [--content content/] [--out dist/] [--templates templates/]
  siteforge serve [--port 8080] [--out dist/] [--content content/] [--templates templates/]
  siteforge new {post|page} <title>

`)
}

func runBuild(args []string) int {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	content := fs.String("content", "content/", "content source directory")
	out := fs.String("out", "dist/", "output directory")
	templates := fs.String("templates", "templates/", "templates directory")
	_ = fs.Parse(args)
	if err := siteforge.Build(siteforge.BuildOptions{
		ContentDir:   *content,
		OutDir:       *out,
		TemplatesDir: *templates,
	}); err != nil {
		fmt.Fprintf(os.Stderr, "build: %v\n", err)
		return 1
	}
	fmt.Printf("built site -> %s\n", *out)
	return 0
}

func runServe(args []string) int {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	port := fs.Int("port", 8080, "HTTP listen port")
	out := fs.String("out", "dist/", "output directory to serve")
	content := fs.String("content", "content/", "content source directory")
	templates := fs.String("templates", "templates/", "templates directory")
	_ = fs.Parse(args)

	opts := siteforge.BuildOptions{
		ContentDir:   *content,
		OutDir:       *out,
		TemplatesDir: *templates,
	}
	if err := siteforge.Build(opts); err != nil {
		fmt.Fprintf(os.Stderr, "initial build: %v\n", err)
		return 1
	}

	var rebuildMu sync.Mutex
	rebuild := func() {
		rebuildMu.Lock()
		defer rebuildMu.Unlock()
		if err := siteforge.Build(opts); err != nil {
			log.Printf("rebuild: %v", err)
			return
		}
		log.Printf("rebuilt %s", *out)
	}

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		fmt.Fprintf(os.Stderr, "watcher: %v\n", err)
		return 1
	}
	defer watcher.Close()
	if err := watchTree(watcher, *content); err != nil {
		fmt.Fprintf(os.Stderr, "watch: %v\n", err)
		return 1
	}

	go func() {
		var debounce <-chan time.Time
		for {
			select {
			case ev, ok := <-watcher.Events:
				if !ok {
					return
				}
				if ev.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove|fsnotify.Rename) != 0 {
					if debounce != nil {
						// reset debounce by draining pending (simple approach: always schedule)
					}
					time.AfterFunc(200*time.Millisecond, rebuild)
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				log.Printf("watch error: %v", err)
			}
		}
	}()

	addr := fmt.Sprintf(":%d", *port)
	fmt.Printf("serving %s at http://localhost%s\n", *out, addr)
	return boolToExit(http.ListenAndServe(addr, http.FileServer(http.Dir(*out))) == nil)
}

func watchTree(w *fsnotify.Watcher, root string) error {
	return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if info.IsDir() {
			return w.Add(path)
		}
		return nil
	})
}

func runNew(args []string) int {
	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: siteforge new {post|page} <title>\n")
		return 1
	}
	kind := args[0]
	title := args[1]
	fs := flag.NewFlagSet("new", flag.ExitOnError)
	content := fs.String("content", "content/", "content directory")
	_ = fs.Parse(args[2:])
	path, err := siteforge.NewScaffold(kind, title, *content)
	if err != nil {
		fmt.Fprintf(os.Stderr, "new: %v\n", err)
		return 1
	}
	fmt.Printf("created %s\n", path)
	return 0
}

func boolToExit(ok bool) int {
	if ok {
		return 0
	}
	return 1
}
