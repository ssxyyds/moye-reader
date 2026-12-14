package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type Reader struct {
	ctx     context.Context
	initial string
}
type Document struct {
	Path    string `json:"path"`
	Text    string `json:"text"`
	Version string `json:"version"`
}
type Entry struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Dir  bool   `json:"dir"`
}

func (r *Reader) Initial() string { return r.initial }
func (r *Reader) Choose() ([]string, error) {
	return runtime.OpenMultipleFilesDialog(r.ctx, runtime.OpenDialogOptions{Title: "打开 Markdown 文档", Filters: []runtime.FileFilter{{DisplayName: "Markdown", Pattern: "*.md;*.markdown;*.mdown;*.mkd"}}})
}
func (r *Reader) Folder() (string, error) {
	return runtime.OpenDirectoryDialog(r.ctx, runtime.OpenDialogOptions{Title: "打开文档文件夹"})
}
func isMD(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown", ".mdown", ".mkd":
		return true
	}
	return false
}
func local(path string) bool {
	return filepath.IsAbs(path) && len(filepath.VolumeName(path)) == 2 && !strings.Contains(path[2:], ":")
}
func (r *Reader) Entries(path string) ([]Entry, error) {
	if !local(path) {
		return nil, errors.New("请选择本机文件夹")
	}
	list, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	entries := []Entry{}
	for _, e := range list {
		if strings.HasPrefix(e.Name(), ".") || e.Name() == "node_modules" || e.Type()&os.ModeSymlink != 0 {
			continue
		}
		if e.IsDir() || isMD(e.Name()) {
			entries = append(entries, Entry{filepath.Join(path, e.Name()), e.Name(), e.IsDir()})
		}
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].Dir && !entries[j].Dir })
	return entries, nil
}
func (r *Reader) Resolve(base, ref string) (string, error) {
	if !local(base) || !filepath.IsLocal(ref) {
		return "", errors.New("链接需位于当前文档所在目录内")
	}
	return filepath.Join(filepath.Dir(base), ref), nil
}
func (r *Reader) Version(path string) (string, error) {
	if !local(path) || !isMD(path) {
		return "", errors.New("请选择本机 Markdown 文件")
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("无法作为文档打开")
	}
	return fmt.Sprintf("%d:%d", info.ModTime().UnixNano(), info.Size()), nil
}
func limited(path string, mb int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	limit := mb << 20
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("文件超过 %d MB，暂不支持", mb)
	}
	return b, err
}
func (r *Reader) Read(path string) (Document, error) {
	path = filepath.Clean(path)
	v, err := r.Version(path)
	if err != nil {
		return Document{}, err
	}
	b, err := limited(path, 16)
	if err != nil {
		return Document{}, err
	}
	if !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 {
		return Document{}, errors.New("请先将文档另存为 UTF-8 编码")
	}
	return Document{path, strings.TrimPrefix(string(b), "\uFEFF"), v}, nil
}
func (r *Reader) Image(base, ref string) (string, error) {
	p, err := r.Resolve(base, ref)
	if err != nil {
		return "", err
	}
	switch strings.ToLower(filepath.Ext(p)) {
	case ".png", ".jpg", ".jpeg", ".webp", ".gif", ".bmp":
	default:
		return "", errors.New("不支持该图片格式")
	}
	// Resolve links beneath the document directory, including Windows junctions.
	root, err := os.OpenRoot(filepath.Dir(base))
	if err != nil {
		return "", err
	}
	defer root.Close()
	f, err := root.Open(ref)
	if err != nil {
		return "", err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 24<<20+1))
	if err != nil {
		return "", err
	}
	mime := http.DetectContentType(b)
	if len(b) > 24<<20 || !strings.HasPrefix(mime, "image/") {
		return "", errors.New("图片无效或超过 24 MB")
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b), nil
}
