package app

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/steipete/gifgrep/internal/testutil"
)

func TestReadInputFileAndURL(t *testing.T) {
	data := testutil.MakeTestGIF()
	tmp := filepath.Join(t.TempDir(), "sample.gif")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	got, err := readInput(tmp)
	if err != nil {
		t.Fatalf("readInput file: %v", err)
	}
	if !bytes.Equal(got, data) {
		t.Fatalf("file data mismatch")
	}

	fileURL := "file://" + tmp
	got, err = readInput(fileURL)
	if err != nil {
		t.Fatalf("readInput file url: %v", err)
	}
	if !bytes.Equal(got, data) {
		t.Fatalf("file url data mismatch")
	}
}

func TestReadInputHTTP(t *testing.T) {
	data := testutil.MakeTestGIF()
	testutil.WithTransport(t, &testutil.FakeTransport{GIFData: data}, func() {
		got, err := readInput("https://example.test/preview.gif")
		if err != nil {
			t.Fatalf("readInput http: %v", err)
		}
		if !bytes.Equal(got, data) {
			t.Fatalf("http data mismatch")
		}
	})
}

func TestRunExtractContactSheet(t *testing.T) {
	data := testutil.MakeTestGIF()
	inPath := filepath.Join(t.TempDir(), "in.gif")
	if err := os.WriteFile(inPath, data, 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}
	outPath := filepath.Join(t.TempDir(), "out.png")

	cmd := SheetCmd{GIF: inPath, Frames: 2, Cols: 2, Padding: 1, Output: outPath}
	if err := cmd.Run(nil, &CLI{}); err != nil {
		t.Fatalf("runExtract failed: %v", err)
	}
	out, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("png decode failed: %v", err)
	}
	if img.Bounds().Dx() != 5 || img.Bounds().Dy() != 2 {
		t.Fatalf("unexpected sheet size %dx%d", img.Bounds().Dx(), img.Bounds().Dy())
	}
}

func TestRunExtractStill(t *testing.T) {
	data := testutil.MakeTestGIF()
	inPath := filepath.Join(t.TempDir(), "in.gif")
	if err := os.WriteFile(inPath, data, 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}
	outPath := filepath.Join(t.TempDir(), "still.png")

	cmd := StillCmd{GIF: inPath, At: DurationValue(60 * time.Millisecond), Output: outPath}
	if err := cmd.Run(nil, &CLI{}); err != nil {
		t.Fatalf("runExtract failed: %v", err)
	}
	out, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	if !bytes.HasPrefix(out, []byte{0x89, 'P', 'N', 'G'}) {
		t.Fatalf("expected png output")
	}
}

func TestBlankOutputPreservesFiles(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("test.gif", testutil.MakeTestGIF(), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, command := range []string{"sheet", "still"} {
		name := command + ".png"
		if err := os.WriteFile(name, []byte("original"), 0o600); err != nil {
			t.Fatal(err)
		}
		args := []string{command, "test.gif"}
		if command == "still" {
			args = append(args, "--at", "0")
		}
		for _, opt := range [][]string{{"--output="}, {"-o", ""}, {"--output", "  "}, {"-o"}} {
			if Run(append(args, opt...)) == 0 {
				t.Errorf("%s accepted %q", command, opt)
			}
		}
		if data, err := os.ReadFile(name); err != nil || string(data) != "original" {
			t.Errorf("%s was overwritten", name)
		}
		if _, err := os.Stat("  "); !os.IsNotExist(err) {
			t.Error("created blank path")
		}
		if Run(args) != 0 {
			t.Fatalf("omitted output should use %s", name)
		}
		if data, err := os.ReadFile(name); err != nil || !bytes.HasPrefix(data, []byte("\x89PNG")) {
			t.Fatalf("no default PNG: %v", err)
		}
	}
}
