package tui

import (
	"bufio"
	"os"

	"github.com/steipete/gifgrep/internal/download"
	"github.com/steipete/gifgrep/internal/model"
	"github.com/steipete/gifgrep/internal/reveal"
)

var (
	downloadToDownloadsFn = download.ToDownloads
	revealFn              = reveal.Reveal
)

func downloadSelected(state *appState, out *bufio.Writer, revealAfter bool) string {
	item, ok := selectedResult(state)
	if !ok {
		return ""
	}
	flashHeader(state, "Downloading…")
	render(state, out, state.lastRows, state.lastCols)
	_ = out.Flush()

	filePath, err := downloadToDownloadsFn(item, state.opts.Cache)
	if err != nil {
		flashHeader(state, "Download error: "+err.Error())
		return ""
	}
	trackSavedPath(state, item, filePath)
	loadSelectedImage(state)
	if revealAfter {
		if err := revealFn(filePath); err != nil {
			flashHeader(state, "Saved (reveal failed)")
			return filePath
		}
		flashHeader(state, "Saved (revealed)")
		return filePath
	}
	flashHeader(state, "Saved")
	return filePath
}

func handleRevealSelected(state *appState, out *bufio.Writer) {
	item, ok := selectedResult(state)
	if !ok {
		return
	}
	filePath, ok := existingPath(state.savedPaths, item)
	if !ok {
		filePath = downloadSelected(state, out, false)
	}
	if filePath == "" {
		// downloadSelected already set a useful status
		return
	}

	if err := revealFn(filePath); err != nil {
		flashHeader(state, "Reveal failed: "+err.Error())
		return
	}
	flashHeader(state, "Revealed")
}

func selectedResult(state *appState) (model.Result, bool) {
	if state.selected < 0 || state.selected >= len(state.results) {
		flashHeader(state, "No selection")
		return model.Result{}, false
	}
	item := state.results[state.selected]
	if item.URL == "" {
		flashHeader(state, "No URL")
		return model.Result{}, false
	}
	return item, true
}

func existingPath(paths map[string]string, item model.Result) (string, bool) {
	path := paths[resultKey(item)]
	if path == "" {
		return "", false
	}
	_, err := os.Stat(path)
	return path, err == nil
}

func localPathForResult(state *appState, item model.Result) (string, bool) {
	if path, ok := existingPath(state.savedPaths, item); ok {
		return path, true
	}
	return existingPath(state.tempPaths, item)
}

func trackSavedPath(state *appState, item model.Result, path string) {
	if path == "" {
		return
	}
	if state.savedPaths == nil {
		state.savedPaths = map[string]string{}
	}
	state.savedPaths[resultKey(item)] = path
}

func resultKey(item model.Result) string {
	if item.URL != "" {
		return "url:" + item.URL
	}
	if item.ID != "" {
		return "id:" + item.ID
	}
	if item.Title != "" {
		return "title:" + item.Title
	}
	return "unknown"
}
