package toolchain

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
)

var (
	versionPattern    = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)+$`)
	jsonVersionField  = regexp.MustCompile(`("version"\s*:\s*)"([^"]*)"`)
	slugInvalidChars  = regexp.MustCompile(`[^a-z0-9._-]+`)
	slugMultiDash     = regexp.MustCompile(`-{2,}`)
)

type ProjectInfo struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	PackageFile string `json:"packageFile"`
	HasAppJSON  bool   `json:"hasAppJson"`
}

type PackageResult struct {
	Version     string `json:"version"`
	PackageFile string `json:"packageFile"`
	OutputPath  string `json:"outputPath"`
}

type appManifest struct {
	Name          string `json:"name"`
	Version       string `json:"version"`
	MinSDKVersion string `json:"min_sdk_version"`
}

type packageManifest struct {
	Name    string            `json:"name"`
	Version string            `json:"version"`
	Scripts map[string]string `json:"scripts"`
}

func SlugifyName(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	if idx := strings.LastIndex(s, "/"); idx >= 0 {
		s = s[idx+1:]
	}
	s = slugInvalidChars.ReplaceAllString(s, "-")
	s = slugMultiDash.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-._")
	return s
}

func PackageFileName(pkgName, appName, fallback string) string {
	for _, candidate := range []string{pkgName, appName, fallback} {
		if slug := SlugifyName(candidate); slug != "" {
			return slug + ".ehpk"
		}
	}
	return "plugin.ehpk"
}

func ValidateVersion(raw string) (string, error) {
	v := strings.TrimSpace(raw)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	v = strings.TrimSpace(v)
	if !versionPattern.MatchString(v) {
		return "", fmt.Errorf("invalid version %q (expected numeric format like 0.1.8)", raw)
	}
	return v, nil
}

func IncrementVersion(raw string) (string, error) {
	v, err := ValidateVersion(raw)
	if err != nil {
		return "", err
	}
	parts := strings.Split(v, ".")
	last := parts[len(parts)-1]
	n, err := strconv.Atoi(last)
	if err != nil {
		return "", fmt.Errorf("invalid version %q: %w", raw, err)
	}
	if len(last) > 1 && last[0] == '0' {
		parts[len(parts)-1] = fmt.Sprintf("%0*d", len(last), n+1)
	} else {
		parts[len(parts)-1] = strconv.Itoa(n + 1)
	}
	return strings.Join(parts, "."), nil
}

func updateJSONVersion(raw []byte, newVersion string) ([]byte, error) {
	loc := jsonVersionField.FindSubmatchIndex(raw)
	if loc == nil {
		return nil, fmt.Errorf("no version field found")
	}
	quoted, err := json.Marshal(newVersion)
	if err != nil {
		return nil, err
	}
	updated := make([]byte, 0, len(raw)+len(quoted))
	updated = append(updated, raw[:loc[3]]...)
	updated = append(updated, quoted...)
	updated = append(updated, raw[loc[1]:]...)

	var check struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(updated, &check); err != nil {
		return nil, fmt.Errorf("updated json is invalid: %w", err)
	}
	if check.Version != newVersion {
		return nil, fmt.Errorf("failed to update top-level version field")
	}
	return updated, nil
}

func InspectProject(dir string) (ProjectInfo, error) {
	if !filepath.IsAbs(dir) {
		return ProjectInfo{}, fmt.Errorf("choose a plugin folder")
	}
	var app appManifest
	var pkg packageManifest
	hasApp := false

	if data, err := os.ReadFile(filepath.Join(dir, "app.json")); err == nil {
		if err := json.Unmarshal(data, &app); err != nil {
			return ProjectInfo{}, fmt.Errorf("read app.json: %w", err)
		}
		hasApp = true
	}
	if data, err := os.ReadFile(filepath.Join(dir, "package.json")); err == nil {
		_ = json.Unmarshal(data, &pkg)
	}

	name := strings.TrimSpace(app.Name)
	if name == "" {
		name = strings.TrimSpace(pkg.Name)
	}
	if name == "" {
		name = filepath.Base(dir)
	}

	version := strings.TrimSpace(app.Version)
	if version == "" {
		version = strings.TrimSpace(pkg.Version)
	}

	return ProjectInfo{
		Name:        name,
		Version:     version,
		PackageFile: PackageFileName(pkg.Name, app.Name, filepath.Base(dir)),
		HasAppJSON:  hasApp,
	}, nil
}

func findEvenhub(dir string) (string, error) {
	local := filepath.Join(dir, "node_modules", ".bin", "evenhub")
	if info, err := os.Stat(local); err == nil && !info.IsDir() && info.Mode().Perm()&0111 != 0 {
		return local, nil
	}
	return Find("evenhub", "Install @evenrealities/evenhub-cli in the project or globally.")
}

func runLogged(ctx context.Context, bin, dir string, log *Log, args ...string) error {
	if log != nil {
		_, _ = fmt.Fprintf(log, "$ %s %s\n", filepath.Base(bin), strings.Join(args, " "))
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+filepath.Dir(bin)+string(os.PathListSeparator)+Path(), "NO_COLOR=1")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if log != nil {
		cmd.Stdout = log
		cmd.Stderr = log
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		if cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
		}
		<-done
		return ctx.Err()
	}
}

func PackageProject(ctx context.Context, dir, customVersion string, log *Log) (PackageResult, error) {
	if !filepath.IsAbs(dir) {
		return PackageResult{}, fmt.Errorf("choose a plugin folder")
	}

	appPath := filepath.Join(dir, "app.json")
	appRaw, err := os.ReadFile(appPath)
	if err != nil {
		return PackageResult{}, fmt.Errorf("open app.json: %w", err)
	}
	var app appManifest
	if err := json.Unmarshal(appRaw, &app); err != nil {
		return PackageResult{}, fmt.Errorf("read app.json: %w", err)
	}

	pkgPath := filepath.Join(dir, "package.json")
	pkgRaw, pkgErr := os.ReadFile(pkgPath)
	hasPkg := pkgErr == nil
	var pkg packageManifest
	if hasPkg {
		if err := json.Unmarshal(pkgRaw, &pkg); err != nil {
			return PackageResult{}, fmt.Errorf("read package.json: %w", err)
		}
	}

	var targetVersion string
	if strings.TrimSpace(customVersion) != "" {
		targetVersion, err = ValidateVersion(customVersion)
		if err != nil {
			return PackageResult{}, err
		}
	} else {
		baseVersion := strings.TrimSpace(app.Version)
		if baseVersion == "" {
			baseVersion = strings.TrimSpace(pkg.Version)
		}
		targetVersion, err = IncrementVersion(baseVersion)
		if err != nil {
			return PackageResult{}, err
		}
	}

	npm, err := Find("npm", "Install Node.js and npm, then reopen the app.")
	if err != nil {
		return PackageResult{}, err
	}
	if _, err := Find("node", "Install Node.js, then reopen the app."); err != nil {
		return PackageResult{}, err
	}
	evenhub, err := findEvenhub(dir)
	if err != nil {
		return PackageResult{}, err
	}

	updatedApp, err := updateJSONVersion(appRaw, targetVersion)
	if err != nil {
		return PackageResult{}, fmt.Errorf("update app.json version: %w", err)
	}

	var updatedPkg []byte
	updatePkg := false
	if hasPkg && strings.TrimSpace(pkg.Version) != "" {
		if b, err := updateJSONVersion(pkgRaw, targetVersion); err == nil {
			updatedPkg = b
			updatePkg = true
		}
	}

	rollback := func() {
		_ = os.WriteFile(appPath, appRaw, 0o644)
		if updatePkg {
			_ = os.WriteFile(pkgPath, pkgRaw, 0o644)
		}
	}

	if err := os.WriteFile(appPath, updatedApp, 0o644); err != nil {
		return PackageResult{}, fmt.Errorf("write app.json: %w", err)
	}
	if updatePkg {
		if err := os.WriteFile(pkgPath, updatedPkg, 0o644); err != nil {
			rollback()
			return PackageResult{}, fmt.Errorf("write package.json: %w", err)
		}
	}

	if strings.TrimSpace(pkg.Scripts["build"]) != "" {
		if err := runLogged(ctx, npm, dir, log, "run", "build"); err != nil {
			rollback()
			return PackageResult{}, fmt.Errorf("npm run build failed: %w. See the development log.", err)
		}
	}

	packageFile := PackageFileName(pkg.Name, app.Name, filepath.Base(dir))
	packArgs := []string{"pack", "app.json", "dist", "-o", packageFile}
	if sdkVer := strings.TrimSpace(app.MinSDKVersion); sdkVer != "" {
		packArgs = append(packArgs, "--sdk-ver", sdkVer)
	}

	if err := runLogged(ctx, evenhub, dir, log, packArgs...); err != nil {
		rollback()
		return PackageResult{}, fmt.Errorf("evenhub pack failed: %w. See the development log.", err)
	}

	return PackageResult{
		Version:     targetVersion,
		PackageFile: packageFile,
		OutputPath:  filepath.Join(dir, packageFile),
	}, nil
}
