package recording

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/dinkisstyle/dkst-even-capture/internal/toolchain"
)

func TestSavePreservesAlphaAndElapsedTime(t *testing.T) {
	ffmpeg, err := toolchain.Find("ffmpeg", "")
	if err != nil {
		t.Skip("FFmpeg is required for the ProRes integration test")
	}
	const width, height = 32, 16
	frame := image.NewNRGBA(image.Rect(0, 0, width, height))
	frame.SetNRGBA(1, 0, color.NRGBA{G: 255, A: 127})
	frame.SetNRGBA(2, 0, color.NRGBA{G: 255, A: 255})
	var pngData bytes.Buffer
	if err := png.Encode(&pngData, frame); err != nil {
		t.Fatal(err)
	}
	rec, err := Start(func(ctx context.Context) ([]byte, error) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(65 * time.Millisecond):
			return pngData.Bytes(), nil
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(rec.Discard)
	time.Sleep(550 * time.Millisecond)
	elapsed := time.Since(rec.started)
	if err := rec.Finish(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := rec.Save(filepath.Join(dir, "unavailable", "overlay.mov")); err == nil {
		t.Fatal("saving to an unavailable directory succeeded")
	}
	path := filepath.Join(dir, "overlay.mov")
	if err := rec.Save(path); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, ffmpeg, "-v", "error", "-i", path, "-f", "rawvideo", "-pix_fmt", "rgba", "pipe:1").Output()
	if err != nil {
		t.Fatal(err)
	}
	count := len(data) / (width * height * 4)
	expected := int(elapsed * FPS / time.Second)
	if count < expected-2 || count > expected+3 {
		t.Fatalf("got %d frames after %s, want approximately %d", count, elapsed, expected)
	}
	if data[3] != 0 || data[7] < 124 || data[7] > 130 || data[11] < 253 {
		t.Fatalf("unexpected alpha values after decoding: %v", []byte{data[3], data[7], data[11]})
	}
}
