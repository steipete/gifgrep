package tui

import (
	"bufio"
	"os"

	"github.com/steipete/gifgrep/internal/clipboard"
	"github.com/steipete/gifgrep/internal/model"
)

var copyToClipboardFn = clipboard.CopyFile

func copySelected(state *appState, out *bufio.Writer) {
	item, ok := selectedResult(state)
	if !ok {
		return
	}
	flashHeader(state, "Copying…")
	render(state, out, state.lastRows, state.lastCols)
	_ = out.Flush()

	filePath := gifPathForResult(state, item)
	if filePath == "" {
		flashHeader(state, "GIF not available")
		return
	}

	if err := copyToClipboardFn(filePath); err != nil {
		flashHeader(state, "Copy failed: "+err.Error())
		return
	}
	flashHeader(state, "Copied to clipboard")
}

func gifPathForResult(state *appState, item model.Result) string {
	if path, ok := localPathForResult(state, item); ok {
		return path
	}

	// Write cached raw GIF bytes to a temp file.
	key := resultKey(item)
	if entry, ok := state.cache[item.PreviewURL]; ok && len(entry.RawGIF) > 0 {
		dir, err := ensureTempDir(state)
		if err != nil {
			return ""
		}
		tmp, err := os.CreateTemp(dir, "gifgrep-*.gif")
		if err != nil {
			return ""
		}
		if _, err := tmp.Write(entry.RawGIF); err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
			return ""
		}
		_ = tmp.Close()
		if state.tempPaths == nil {
			state.tempPaths = map[string]string{}
		}
		state.tempPaths[key] = tmp.Name()
		return tmp.Name()
	}

	return ""
}
