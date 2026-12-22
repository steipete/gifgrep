package app

import (
	"errors"
	"math"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/alecthomas/kong"
	"github.com/steipete/gifgrep/gifdecode"
	"github.com/steipete/gifgrep/internal/imageinput"
	"github.com/steipete/gifgrep/internal/reveal"
	"github.com/steipete/gifgrep/internal/stills"
)

func (c *StillCmd) Run(_ *kong.Context, cli *CLI) error {
	decoded, err := decodeInput(c.GIF, c.Output)
	if err != nil {
		return err
	}
	frame, _, err := stills.FrameAtPNG(decoded, time.Duration(c.At))
	if err != nil {
		return err
	}
	return writeOutput(c.Output, frame, cli.Globals.Reveal)
}

func (c *SheetCmd) Run(_ *kong.Context, cli *CLI) error {
	if c.Frames < 1 {
		return errors.New("bad args: --frames must be >= 1")
	}
	if c.Cols < 0 {
		return errors.New("bad args: --cols must be >= 0")
	}
	if c.Padding < 0 {
		return errors.New("bad args: --padding must be >= 0")
	}
	decoded, err := decodeInput(c.GIF, c.Output)
	if err != nil {
		return err
	}
	sheet, err := stills.ContactSheet(decoded, stills.SheetOptions{
		Count: c.Frames, Columns: c.Cols, Padding: c.Padding,
	})
	if err != nil {
		return err
	}
	return writeOutput(c.Output, sheet, cli.Globals.Reveal)
}

func decodeInput(input, output string) (*gifdecode.Frames, error) {
	if strings.TrimSpace(input) == "" {
		return nil, errors.New("missing GIF input")
	}
	if strings.TrimSpace(output) == "" {
		return nil, errors.New("--output requires a file path or '-' for stdout")
	}
	data, err := readInput(input)
	if err != nil {
		return nil, err
	}
	// Extraction follows the full source timeline, without preview caps.
	return gifdecode.Decode(data, gifdecode.Options{MaxFrames: -1, MaxDelay: time.Duration(math.MaxInt64)})
}

func readInput(input string) ([]byte, error) {
	if strings.HasPrefix(input, "http://") || strings.HasPrefix(input, "https://") {
		return imageinput.Fetch(input, 20*time.Second)
	}
	if strings.HasPrefix(input, "file://") {
		parsed, err := url.Parse(input)
		if err != nil {
			return nil, err
		}
		return imageinput.ReadFile(parsed.Path)
	}
	return imageinput.ReadFile(input)
}

func writeOutput(path string, data []byte, show bool) error {
	if path == "-" {
		_, err := os.Stdout.Write(data)
		return err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return err
	}
	if show {
		return reveal.Reveal(path)
	}
	return nil
}
