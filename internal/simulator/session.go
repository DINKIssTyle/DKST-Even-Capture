package simulator

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/dinkisstyle/dkst-even-capture/internal/toolchain"
)

const simulatorInstall = "Install with: npm install -g @evenrealities/evenhub-simulator"

type Session struct {
	base    string
	process *toolchain.Process
	client  *http.Client
}

func AppURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", fmt.Errorf("enter a plugin URL beginning with http:// or https://")
	}
	return u.String(), nil
}

func Launch(ctx context.Context, target string) (*Session, error) {
	target, err := AppURL(target)
	if err != nil {
		return nil, err
	}
	path, err := toolchain.Find("evenhub-simulator", simulatorInstall)
	if err != nil {
		return nil, err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	port := strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	_ = listener.Close()
	process, err := toolchain.Start(path, "", "--automation-port", port, target)
	if err != nil {
		return nil, fmt.Errorf("start simulator: %w", err)
	}
	session := &Session{
		base: "http://127.0.0.1:" + port, process: process,
		client: &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{}},
	}
	tick := time.NewTicker(150 * time.Millisecond)
	defer tick.Stop()
	for {
		body, err := session.request(ctx, http.MethodGet, "/api/ping", nil, 256)
		if err == nil && strings.TrimSpace(string(body)) == "pong" && session.Running() {
			return session, nil
		}
		select {
		case <-ctx.Done():
			session.Close()
			return nil, fmt.Errorf("simulator did not become ready: %w", ctx.Err())
		case <-process.Done():
			return nil, fmt.Errorf("simulator exited before becoming ready: %v\n%s", process.Err(), process.Log.String())
		case <-tick.C:
		}
	}
}

func (s *Session) ProcessIDs() []int {
	root := s.process.PID()
	ids := []int{root}
	children, _ := exec.Command("/usr/bin/pgrep", "-g", strconv.Itoa(root)).Output()
	for _, value := range strings.Fields(string(children)) {
		if pid, err := strconv.Atoi(value); err == nil && pid != root {
			ids = append(ids, pid)
		}
	}
	return ids
}

func (s *Session) Running() bool {
	select {
	case <-s.process.Done():
		return false
	default:
		return true
	}
}

func (s *Session) Close() {
	s.process.Stop()
	s.client.CloseIdleConnections()
}

func (s *Session) Frame(ctx context.Context) ([]byte, error) {
	body, err := s.request(ctx, http.MethodGet, "/api/screenshot/glasses", nil, 2<<20)
	if err != nil {
		return nil, err
	}
	config, err := png.DecodeConfig(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("invalid simulator PNG: %w", err)
	}
	if config.Width != 576 || config.Height != 288 {
		return nil, fmt.Errorf("unexpected glasses framebuffer size: %d × %d", config.Width, config.Height)
	}
	return body, nil
}

func (s *Session) Input(ctx context.Context, action string) error {
	switch action {
	case "up", "down", "click", "double_click", "long_press", "long_press_release", "context_menu":
	default:
		return fmt.Errorf("unknown glasses action")
	}
	body, err := json.Marshal(map[string]string{"action": action})
	if err != nil {
		return err
	}
	_, err = s.request(ctx, http.MethodPost, "/api/input", body, 4096)
	return err
}

func (s *Session) request(ctx context.Context, method, endpoint string, body []byte, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, s.base+endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return nil, fmt.Errorf("simulator returned HTTP %d", resp.StatusCode)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("simulator response exceeded the size limit")
	}
	return data, nil
}
