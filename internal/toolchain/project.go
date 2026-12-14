package toolchain

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var (
	ansi         = regexp.MustCompile("\\x1b\\[[0-?]*[ -/]*[@-~]")
	simpleVite   = regexp.MustCompile(`^vite(?:[ \t]+[[:alnum:]_./:=@-]+)*$`)
	localAddress = regexp.MustCompile(`https?://(?:localhost|127(?:\.[0-9]{1,3}){3}|\[::1\]):[0-9]+[^\s"<>]*`)
)

func CleanLog(p *Process) string {
	return CleanLogText(&p.Log)
}

func CleanLogText(l *Log) string {
	if l == nil {
		return ""
	}
	return ansi.ReplaceAllString(l.String(), "")
}

func LaunchProject(dir string) (*Process, error) {
	if !filepath.IsAbs(dir) {
		return nil, fmt.Errorf("choose a plugin folder")
	}
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return nil, fmt.Errorf("open package.json: %w", err)
	}
	var pkg struct{ Scripts map[string]string }
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil, fmt.Errorf("read package.json: %w", err)
	}
	if strings.TrimSpace(pkg.Scripts["dev"]) == "" {
		return nil, fmt.Errorf("package.json does not define a dev script")
	}
	npm, err := Find("npm", "Install Node.js and npm, then reopen the app.")
	if err != nil {
		return nil, err
	}
	if _, err := Find("node", "Install Node.js, then reopen the app."); err != nil {
		return nil, err
	}
	return Start(npm, dir, projectArgs(pkg.Scripts["dev"])...)
}

func projectArgs(script string) []string {
	args := []string{"run", "dev"}
	script = strings.TrimSpace(script)
	if !simpleVite.MatchString(script) || strings.Contains(script, "--port") {
		return args
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:5173")
	if err == nil {
		_ = listener.Close()
		return args
	}
	if !errors.Is(err, syscall.EADDRINUSE) {
		return args
	}
	// Some Vite versions stall while probing an occupied default port on macOS.
	listener, err = net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return args
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	return append(args, "--", "--port", strconv.Itoa(port), "--strictPort")
}

func WaitForProjectURL(ctx context.Context, p *Process) (string, error) {
	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()
	for {
		matches := localAddress.FindAllString(CleanLog(p), -1)
		for i := len(matches) - 1; i >= 0; i-- {
			candidate, err := url.Parse(matches[i])
			if err != nil {
				continue
			}
			conn, err := (&net.Dialer{Timeout: 150 * time.Millisecond}).DialContext(ctx, "tcp", candidate.Host)
			if err == nil {
				_ = conn.Close()
				return candidate.String(), nil
			}
		}
		select {
		case <-p.Done():
			return "", fmt.Errorf("npm run dev exited: %v. See the project log.", p.Err())
		case <-ctx.Done():
			return "", nil
		case <-tick.C:
		}
	}
}
