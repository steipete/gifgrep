package download

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/steipete/gifgrep/internal/imageinput"
	"github.com/steipete/gifgrep/internal/model"
)

func ToDownloads(item model.Result, cache model.CacheOptions) (string, error) {
	dir, err := DefaultDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	filename := filenameForResult(item)
	finalPath, err := reserveFilePath(dir, filename)
	if err != nil {
		return "", err
	}
	saved := false
	defer func() {
		if !saved {
			_ = os.Remove(finalPath)
		}
	}()
	cachePath := cachedDownloadPath(item.URL, cache)
	if cachePath != "" {
		pruneDownloadCache(filepath.Dir(cachePath), cache)
	}
	if cachePath != "" && copyCachedDownload(cachePath, finalPath, cache) == nil {
		saved = true
		return finalPath, nil
	}
	if err := downloadGIFToFile(item.URL, finalPath); err != nil {
		return "", err
	}
	saved = true
	if cachePath != "" {
		storeCachedDownload(finalPath, cachePath, cache)
	}
	return finalPath, nil
}

func DefaultDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Downloads"), nil
}

func filenameForResult(item model.Result) string {
	name := strings.TrimSpace(item.Title)
	if name == "" {
		name = strings.TrimSpace(item.ID)
	}
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		name = filenameFromURL(item.URL)
	}
	if name == "" {
		name = "gif"
	}
	name = sanitizeFilename(name)
	if !strings.HasSuffix(strings.ToLower(name), ".gif") {
		name += ".gif"
	}
	const maxLen = 80
	if len(name) > maxLen {
		// Sanitized names are ASCII and always end in a four-byte GIF extension.
		name = name[:maxLen-4] + name[len(name)-4:]
	}
	return name
}

func filenameFromURL(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	base := path.Base(parsed.Path)
	if base == "." || base == "/" {
		return ""
	}
	return base
}

func sanitizeFilename(name string) string {
	clean := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '_':
			return r
		}
		return '_'
	}, name)
	out := strings.Trim(clean, "._-")
	if out == "" {
		return "gif"
	}
	return out
}

func reserveFilePath(dir, filename string) (string, error) {
	base := strings.TrimSuffix(filename, filepath.Ext(filename))
	ext := filepath.Ext(filename)
	for i := 0; i < 1000; i++ {
		name := filename
		if i > 0 {
			name = fmt.Sprintf("%s-%d%s", base, i, ext)
		}
		candidate := filepath.Join(dir, name)
		// Reserve before fetching/copying so simultaneous saves cannot overwrite
		// each other. The caller removes the reservation on failure.
		file, err := os.OpenFile(candidate, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if err := file.Close(); err != nil {
			_ = os.Remove(candidate)
			return "", err
		}
		return candidate, nil
	}
	return "", errors.New("could not pick filename")
}

func downloadGIFToFile(gifURL, dest string) error {
	resp, err := imageinput.Open(context.Background(), gifURL, 20*time.Second)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	return writeFileAtomic(resp.Body, dest)
}
