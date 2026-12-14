package toolchain

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIncrementVersion(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"0.1.7", "0.1.8"},
		{"0.1.9", "0.1.10"},
		{"0.1.42", "0.1.43"},
		{"1.0.0", "1.0.1"},
		{"1.05", "1.06"},
		{"1.09", "1.10"},
		{"v0.1.7", "0.1.8"},
	}
	for _, tc := range cases {
		got, err := IncrementVersion(tc.in)
		if err != nil {
			t.Fatalf("IncrementVersion(%q) unexpected error: %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("IncrementVersion(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if _, err := IncrementVersion("invalid"); err == nil {
		t.Error("expected error for invalid version")
	}
	if _, err := IncrementVersion("1"); err == nil {
		t.Error("expected error for single-segment version")
	}
}

func TestValidateVersion(t *testing.T) {
	got, err := ValidateVersion("  v2.3.4 ")
	if err != nil || got != "2.3.4" {
		t.Fatalf("ValidateVersion = (%q, %v), want (\"2.3.4\", nil)", got, err)
	}
	if _, err := ValidateVersion("1.2.x"); err == nil {
		t.Error("expected error for non-numeric version")
	}
}

func TestPackageFileName(t *testing.T) {
	cases := []struct {
		pkg, app, fallback string
		want               string
	}{
		{"dkst-aircraft", "DKST-Aircraft", "DKST-Aircraft", "dkst-aircraft.ehpk"},
		{"dkst-rsvp", "DKST RSVP", "DKST RSVP", "dkst-rsvp.ehpk"},
		{"@dkst/even-web-gateway", "DKST Web Gateway", "even-plugin", "even-web-gateway.ehpk"},
		{"", "DKST RSVP", "folder", "dkst-rsvp.ehpk"},
		{"", "", "My Plugin", "my-plugin.ehpk"},
	}
	for _, tc := range cases {
		got := PackageFileName(tc.pkg, tc.app, tc.fallback)
		if got != tc.want {
			t.Errorf("PackageFileName(%q, %q, %q) = %q, want %q", tc.pkg, tc.app, tc.fallback, got, tc.want)
		}
	}
}

func TestUpdateJSONVersion(t *testing.T) {
	raw := "{\n  \"name\": \"DKST-Aircraft\",\n  \"version\": \"0.1.7\",\n  \"min_sdk_version\": \"0.0.16\"\n}\n"
	updated, err := updateJSONVersion([]byte(raw), "0.1.8")
	if err != nil {
		t.Fatalf("updateJSONVersion error: %v", err)
	}
	want := "{\n  \"name\": \"DKST-Aircraft\",\n  \"version\": \"0.1.8\",\n  \"min_sdk_version\": \"0.0.16\"\n}\n"
	if string(updated) != want {
		t.Errorf("got:\n%s\nwant:\n%s", string(updated), want)
	}
}

func TestInspectProject(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.json"), []byte(`{"name":"DKST RSVP","version":"0.1.12"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"dkst-rsvp","version":"0.1.12"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := InspectProject(dir)
	if err != nil {
		t.Fatalf("InspectProject error: %v", err)
	}
	if !info.HasAppJSON || info.Name != "DKST RSVP" || info.Version != "0.1.12" || info.PackageFile != "dkst-rsvp.ehpk" {
		t.Errorf("unexpected ProjectInfo: %+v", info)
	}
}

func TestPackageProjectSuccessAndRollback(t *testing.T) {
	dir := t.TempDir()
	appOrig := "{\n  \"name\": \"Test Plugin\",\n  \"version\": \"0.1.7\",\n  \"min_sdk_version\": \"0.0.16\"\n}\n"
	pkgOrig := "{\n  \"name\": \"test-plugin\",\n  \"version\": \"0.1.7\",\n  \"scripts\": {}\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "app.json"), []byte(appOrig), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(pkgOrig), 0o644); err != nil {
		t.Fatal(err)
	}
	binDir := filepath.Join(dir, "node_modules", ".bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Stub evenhub CLI that writes the requested output file
	stub := "#!/bin/sh\nwhile [ $# -gt 0 ]; do\n  if [ \"$1\" = \"-o\" ]; then out=\"$2\"; shift 2; continue; fi\n  shift\ndone\necho packed > \"$out\"\n"
	if err := os.WriteFile(filepath.Join(binDir, "evenhub"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}

	// 1. Auto-increment (+0.0.1 -> 0.1.8)
	var log Log
	res, err := PackageProject(context.Background(), dir, "", &log)
	if err != nil {
		t.Fatalf("PackageProject auto error: %v\nlog: %s", err, log.String())
	}
	if res.Version != "0.1.8" || res.PackageFile != "test-plugin.ehpk" {
		t.Errorf("unexpected result: %+v", res)
	}
	if _, err := os.Stat(filepath.Join(dir, "test-plugin.ehpk")); err != nil {
		t.Errorf("expected test-plugin.ehpk to exist: %v", err)
	}
	appBytes, _ := os.ReadFile(filepath.Join(dir, "app.json"))
	if !strings.Contains(string(appBytes), `"version": "0.1.8"`) {
		t.Errorf("app.json not updated: %s", string(appBytes))
	}

	// 2. Custom version (0.2.0)
	res, err = PackageProject(context.Background(), dir, "0.2.0", &log)
	if err != nil {
		t.Fatalf("PackageProject custom error: %v", err)
	}
	if res.Version != "0.2.0" || res.PackageFile != "test-plugin.ehpk" {
		t.Errorf("unexpected custom result: %+v", res)
	}

	// 3. Failure rolls back version files
	failStub := "#!/bin/sh\necho pack failed >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(binDir, "evenhub"), []byte(failStub), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := PackageProject(context.Background(), dir, "", &log); err == nil {
		t.Fatal("expected error from failing evenhub stub")
	}
	appBytes, _ = os.ReadFile(filepath.Join(dir, "app.json"))
	if !strings.Contains(string(appBytes), `"version": "0.2.0"`) {
		t.Errorf("expected app.json to roll back to 0.2.0, got: %s", string(appBytes))
	}
}
