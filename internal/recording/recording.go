package recording

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dinkisstyle/dkst-even-capture/internal/toolchain"
)

const FPS = 30

type Recording struct {
	dir      string
	path     string
	started  time.Time
	stop     chan struct{}
	done     chan struct{}
	stopOnce sync.Once
	encoder  *os.Process
	mu       sync.Mutex
	stopped  time.Time
	err      error
}

func Start(frame func(context.Context) ([]byte, error)) (*Recording, error) {
	ffmpeg, err := toolchain.Find("ffmpeg", "Install FFmpeg with Homebrew: brew install ffmpeg")
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "dkst-even-capture-")
	if err != nil {
		return nil, err
	}
	r := &Recording{dir: dir, path: filepath.Join(dir, "recording.mov"), stop: make(chan struct{}), done: make(chan struct{})}
	cmd := exec.Command(ffmpeg, "-hide_banner", "-loglevel", "error", "-nostdin",
		"-f", "image2pipe", "-framerate", strconv.Itoa(FPS), "-vcodec", "png", "-i", "pipe:0",
		"-an", "-c:v", "prores_ks", "-profile:v", "4444", "-pix_fmt", "yuva444p10le", "-alpha_bits", "16", r.path)
	var log toolchain.Log
	cmd.Stderr = &log
	pipe, err := cmd.StdinPipe()
	if err != nil {
		r.Discard()
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		_ = pipe.Close()
		r.Discard()
		return nil, err
	}
	r.encoder = cmd.Process
	r.started = time.Now()
	go func() {
		defer close(r.done)
		captureErr := r.capture(pipe, frame)
		_ = pipe.Close()
		// Leave time to finish the MOV index, but do not wait indefinitely on a stalled encoder.
		timeout := time.AfterFunc(15*time.Second, func() { _ = cmd.Process.Kill() })
		err := cmd.Wait()
		timeout.Stop()
		switch {
		case err != nil:
			r.err = fmt.Errorf("FFmpeg could not finish the MOV: %w %s", err, strings.TrimSpace(log.String()))
		case captureErr != nil:
			r.err = captureErr
		}
	}()
	return r, nil
}

func (r *Recording) capture(out io.Writer, frame func(context.Context) ([]byte, error)) error {
	var previous []byte
	ticker := time.NewTicker(time.Second / FPS)
	defer ticker.Stop()
	written := 0
	var lastFrameError error
	lastSuccess := r.started
	writeUntil := func(total int) error {
		for written < total {
			if _, err := out.Write(previous); err != nil {
				return err
			}
			written++
		}
		return nil
	}
	for {
		select {
		case <-r.stop:
			r.mu.Lock()
			end := r.stopped
			r.mu.Unlock()
			if len(previous) == 0 {
				return fmt.Errorf("no glasses frame was received: %v", lastFrameError)
			}
			return writeUntil(max(1, int(end.Sub(r.started)*FPS/time.Second), written))
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
			data, err := frame(ctx)
			cancel()
			r.mu.Lock()
			end := r.stopped
			r.mu.Unlock()
			if !end.IsZero() {
				if len(previous) == 0 && err == nil {
					previous = data
				}
				continue
			}
			now := time.Now()
			slot := int(now.Sub(r.started) * FPS / time.Second)
			if err == nil {
				lastSuccess = now
				if len(previous) == 0 {
					previous = data
				}
			} else {
				lastFrameError = err
			}
			if len(previous) > 0 {
				if err := writeUntil(max(1, slot)); err != nil {
					return err
				}
				if err == nil {
					previous = data
				}
			}
			if now.Sub(lastSuccess) >= 2*time.Second {
				return fmt.Errorf("glasses frame unavailable: %w", lastFrameError)
			}
		}
	}
}

func (r *Recording) Finished() bool {
	select {
	case <-r.done:
		return true
	default:
		return false
	}
}

func (r *Recording) Finish() error {
	r.stopOnce.Do(func() {
		r.mu.Lock()
		r.stopped = time.Now()
		r.mu.Unlock()
		close(r.stop)
	})
	select {
	case <-r.done:
	case <-time.After(16 * time.Second):
		_ = r.encoder.Kill()
		<-r.done
	}
	return r.err
}

func (r *Recording) Save(path string) error {
	src, err := os.Open(r.path)
	if err != nil {
		return err
	}
	defer src.Close()
	output, err := os.CreateTemp(filepath.Dir(path), ".dkst-even-capture-*.mov")
	if err != nil {
		return err
	}
	defer os.Remove(output.Name())
	_, copyErr := io.Copy(output, src)
	closeErr := output.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(output.Name(), path)
}

func (r *Recording) Discard() {
	_ = os.RemoveAll(r.dir)
}
