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
	doc := filepath.Join(dir, "说明.md")
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"说明.md", "notes.markdown", ".hidden.md", "ignore.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	files, err := r.Entries(dir)
	if err != nil || len(files) != 3 || !files[0].Dir {
		t.Fatal(files, err)
	}
	for _, ref := range []string{"../outside.md", `C:\other.md`, `\\remote\file.md`} {
		if _, err = r.Resolve(doc, ref); err == nil {
			t.Fatal(ref)
		}
	}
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
}
