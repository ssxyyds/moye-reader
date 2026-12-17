package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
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
func isImage(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".webp", ".gif", ".bmp", ".svg":
		return true
	}
	return false
}
func isExecutable(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".exe", ".bat", ".cmd", ".com", ".msi", ".msp", ".ps1", ".psm1", ".vbs", ".vbe", ".js", ".jse", ".wsf", ".wsh", ".scr", ".pif", ".lnk", ".hta", ".reg", ".cpl", ".msc", ".jar":
		return true
	}
	return false
}
func isDriveLetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}
func local(path string) bool {
	return filepath.IsAbs(path) && len(filepath.VolumeName(path)) == 2 && !strings.Contains(path[2:], ":")
}
func resolveWithMDFallback(target string) string {
	if _, err := os.Stat(target); err == nil {
		return target
	}
	if filepath.Ext(target) == "" {
		for _, ext := range []string{".md", ".markdown"} {
			cand := target + ext
			if info, err := os.Stat(cand); err == nil && info.Mode().IsRegular() {
				return cand
			}
		}
	}
	return target
}
func tryUnescapePath(ref string) []string {
	candidates := []string{}
	if unescaped, err := url.PathUnescape(ref); err == nil && unescaped != ref {
		candidates = append(candidates, unescaped)
	}
	candidates = append(candidates, ref)
	return candidates
}
func (r *Reader) Entries(path string) ([]Entry, error) {
	path = filepath.Clean(path)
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
	ref = strings.TrimSpace(ref)
	if strings.HasPrefix(ref, "<") && strings.HasSuffix(ref, ">") && len(ref) >= 2 {
		ref = strings.TrimSpace(ref[1 : len(ref)-1])
	}
	if idx := strings.IndexAny(ref, "?#"); idx >= 0 {
		ref = ref[:idx]
	}
	if ref == "" {
		return "", errors.New("无效的链接地址")
	}
	if strings.HasPrefix(ref, `\\`) || strings.HasPrefix(ref, `//`) {
		return "", errors.New("暂不支持打开网络共享路径")
	}
	// Support file:// URLs (e.g. file:///E:/docs/a.md)
	if strings.HasPrefix(strings.ToLower(ref), "file://") {
		u, err := url.Parse(ref)
		if err != nil {
			return "", errors.New("无效的文件链接")
		}
		if u.Host != "" && !strings.EqualFold(u.Host, "localhost") {
			return "", errors.New("暂不支持打开网络共享路径")
		}
		p := u.Path
		if len(p) >= 3 && p[0] == '/' && isDriveLetter(p[1]) && p[2] == ':' {
			p = p[1:]
		}
		target := filepath.Clean(filepath.FromSlash(p))
		if !local(target) {
			return "", errors.New("仅支持本机文件路径")
		}
		return resolveWithMDFallback(target), nil
	}

	candidates := tryUnescapePath(ref)
	var fallback string
	for _, cand := range candidates {
		// Windows absolute path (E:\..., E:/..., /E:/...)
		norm := cand
		if len(norm) >= 3 && norm[0] == '/' && isDriveLetter(norm[1]) && norm[2] == ':' {
			norm = norm[1:]
		}
		if len(norm) >= 2 && isDriveLetter(norm[0]) && norm[1] == ':' {
			if len(norm) == 2 || (norm[2] != '/' && norm[2] != '\\') {
				return "", errors.New("无效的本机路径")
			}
			target := filepath.Clean(filepath.FromSlash(norm))
			if !local(target) {
				return "", errors.New("仅支持本机文件路径")
			}
			resolved := resolveWithMDFallback(target)
			if _, err := os.Stat(resolved); err == nil {
				return resolved, nil
			}
			if fallback == "" {
				fallback = resolved
			}
			continue
		}

		if !local(base) {
			return "", errors.New("当前文档路径无效")
		}
		baseDir := filepath.Dir(base)

		// Repo/root-relative path like /docs/guide.md: walk upward to find matching root.
		if strings.HasPrefix(cand, "/") || strings.HasPrefix(cand, `\`) {
			rel := strings.TrimLeft(filepath.FromSlash(cand), `\/`)
			if rel == "" {
				continue
			}
			dir := baseDir
			for range 12 {
				target := resolveWithMDFallback(filepath.Clean(filepath.Join(dir, rel)))
				if local(target) {
					if _, err := os.Stat(target); err == nil {
						return target, nil
					}
				}
				parent := filepath.Dir(dir)
				if parent == dir {
					break
				}
				dir = parent
			}
			if fallback == "" {
				fallback = filepath.Clean(filepath.Join(baseDir, rel))
			}
			continue
		}

		// Standard relative path, including parent/sibling traversal (../, ../../)
		target := filepath.Clean(filepath.Join(baseDir, filepath.FromSlash(cand)))
		if !local(target) {
			return "", errors.New("仅支持本机文件路径")
		}
		resolved := resolveWithMDFallback(target)
		if _, err := os.Stat(resolved); err == nil {
			return resolved, nil
		}
		if fallback == "" {
			fallback = resolved
		}
	}
	if fallback != "" {
		return fallback, nil
	}
	return "", errors.New("无法解析该链接路径")
}
func (r *Reader) Kind(path string) (string, error) {
	path = filepath.Clean(path)
	if !local(path) {
		return "", errors.New("仅支持本机文件或文件夹")
	}
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("找不到文件：%s", filepath.Base(path))
		}
		return "", err
	}
	if info.IsDir() {
		return "dir", nil
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("无法打开该类型项目")
	}
	if isMD(path) {
		return "markdown", nil
	}
	if isImage(path) {
		return "image", nil
	}
	return "file", nil
}
func shellExecute(verb, file, args string) error {
	v, err := windows.UTF16PtrFromString(verb)
	if err != nil {
		return err
	}
	f, err := windows.UTF16PtrFromString(file)
	if err != nil {
		return err
	}
	var a *uint16
	if args != "" {
		a, err = windows.UTF16PtrFromString(args)
		if err != nil {
			return err
		}
	}
	return windows.ShellExecute(0, v, f, a, nil, windows.SW_SHOWNORMAL)
}
func (r *Reader) Reveal(path string) error {
	path = filepath.Clean(path)
	if !local(path) {
		return errors.New("仅支持本机路径")
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return shellExecute("open", "explorer.exe", `"`+path+`"`)
	}
	return shellExecute("open", "explorer.exe", `/select,"`+path+`"`)
}
func (r *Reader) OpenLocal(path string) (string, error) {
	path = filepath.Clean(path)
	if !local(path) {
		return "", errors.New("仅支持本机文件")
	}
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("找不到文件：%s", filepath.Base(path))
		}
		return "", err
	}
	if info.IsDir() {
		if err := r.Reveal(path); err != nil {
			return "", err
		}
		return "revealed", nil
	}
	if isExecutable(path) {
		if err := r.Reveal(path); err != nil {
			return "", err
		}
		return "revealed", nil
	}
	if err := shellExecute("open", path, ""); err != nil {
		return "", err
	}
	return "opened", nil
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
	var p string
	var err error
	if base == "" && local(filepath.Clean(ref)) {
		p = filepath.Clean(ref)
	} else {
		p, err = r.Resolve(base, ref)
		if err != nil {
			return "", err
		}
	}
	if !isImage(p) {
		return "", errors.New("不支持该图片格式")
	}
	info, err := os.Stat(p)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("无法读取该图片")
	}
	b, err := limited(p, 24)
	if err != nil {
		return "", err
	}
	ext := strings.ToLower(filepath.Ext(p))
	if ext == ".svg" {
		if !utf8.Valid(b) || !bytes.Contains(bytes.ToLower(b), []byte("<svg")) {
			return "", errors.New("无效的 SVG 图片")
		}
		return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(b), nil
	}
	mime := http.DetectContentType(b)
	if !strings.HasPrefix(mime, "image/") {
		return "", errors.New("图片无效或格式不受支持")
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b), nil
}
