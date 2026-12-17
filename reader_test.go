package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDocument(t *testing.T) {
	r := Reader{}
	dir := t.TempDir()
	p := filepath.Join(dir, "设计.MD")
	put := func(s string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	put("\ufeff# 设计")
	d, err := r.Read(p)
	if err != nil || d.Text != "# 设计" {
		t.Fatal(d, err)
	}
	put("# 修改版本")
	v, err := r.Version(p)
	if err != nil || v == d.Version {
		t.Fatal("未检测到修改", err)
	}
	put("\xff")
	if _, err = r.Read(p); err == nil {
		t.Fatal("invalid UTF8")
	}
	for _, path := range []string{`relative.md`, `\\remote\files\x.md`, filepath.Join(dir, "xxx.txt")} {
		if _, err = r.Read(path); err == nil {
			t.Fatal(path)
		}
	}
}
func TestFiles(t *testing.T) {
	r := Reader{}
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	assets := filepath.Join(dir, "assets")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(assets, 0700); err != nil {
		t.Fatal(err)
	}
	doc := filepath.Join(dir, "说明.md")
	subDoc := filepath.Join(sub, "设计.md")
	for _, name := range []string{"说明.md", "notes.markdown", ".hidden.md", "ignore.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("# hi"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(subDoc, []byte("# sub"), 0600); err != nil {
		t.Fatal(err)
	}
	files, err := r.Entries(dir)
	if err != nil || len(files) != 4 || !files[0].Dir {
		t.Fatal(files, err)
	}
	// Remote UNC / network paths must still be rejected
	for _, ref := range []string{`\\remote\file.md`, `//remote/file.md`, `file://remote/share/file.md`} {
		if _, err = r.Resolve(doc, ref); err == nil {
			t.Fatalf("expected network path %q to be rejected", ref)
		}
	}
	// Parent directory traversal (../) should now work
	if got, err := r.Resolve(subDoc, "../说明.md"); err != nil || got != doc {
		t.Fatalf("parent relative link failed: got=%q err=%v", got, err)
	}
	// Extensionless markdown fallback
	if got, err := r.Resolve(subDoc, "../说明"); err != nil || got != doc {
		t.Fatalf("extensionless md fallback failed: got=%q err=%v", got, err)
	}
	// file:/// URI with percent-encoding and query/hash
	fileURL := "file:///" + strings.ReplaceAll(doc, `\`, "/") + "?v=1#top"
	if got, err := r.Resolve(subDoc, fileURL); err != nil || got != doc {
		t.Fatalf("file:/// URI failed: got=%q err=%v", got, err)
	}
	// Absolute local path
	if got, err := r.Resolve(subDoc, doc); err != nil || got != doc {
		t.Fatalf("absolute path failed: got=%q err=%v", got, err)
	}
	// Repo/root-relative path (/sub/设计.md resolved from parent dir)
	if got, err := r.Resolve(subDoc, "/sub/设计.md"); err != nil || got != subDoc {
		t.Fatalf("root-relative path failed: got=%q err=%v", got, err)
	}
	// Kind detection
	if k, err := r.Kind(doc); err != nil || k != "markdown" {
		t.Fatalf("Kind markdown: %q %v", k, err)
	}
	if k, err := r.Kind(sub); err != nil || k != "dir" {
		t.Fatalf("Kind dir: %q %v", k, err)
	}
	if k, err := r.Kind(filepath.Join(dir, "ignore.txt")); err != nil || k != "file" {
		t.Fatalf("Kind file: %q %v", k, err)
	}
	// Image in subdirectory and sibling ../assets directory + SVG support
	p, err := r.Resolve(doc, "sub/插图.png")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(p, []byte("\x89PNG\r\n\x1a\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if s, err := r.Image(doc, "sub/插图.png"); err != nil || !strings.HasPrefix(s, "data:image/png;base64,") {
		t.Fatal(s, err)
	}
	parentImg := filepath.Join(assets, "arch.png")
	if err = os.WriteFile(parentImg, []byte("\x89PNG\r\n\x1a\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if s, err := r.Image(subDoc, "../assets/arch.png"); err != nil || !strings.HasPrefix(s, "data:image/png;base64,") {
		t.Fatalf("parent image failed: %q %v", s, err)
	}
	if k, err := r.Kind(parentImg); err != nil || k != "image" {
		t.Fatalf("Kind image: %q %v", k, err)
	}
	svgImg := filepath.Join(assets, "logo.svg")
	if err = os.WriteFile(svgImg, []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`), 0600); err != nil {
		t.Fatal(err)
	}
	if s, err := r.Image(subDoc, "../assets/logo.svg"); err != nil || !strings.HasPrefix(s, "data:image/svg+xml;base64,") {
		t.Fatalf("svg image failed: %q %v", s, err)
	}
}
