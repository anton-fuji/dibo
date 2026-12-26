package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckLinkedRoot(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, defaultOutput), []byte("**/.env\n**/*.key\n**/*.pem\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "linked")
	if err := os.Symlink(dir, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	c, out, _ := newTestCmd()
	if err := checkCmd.RunE(c, []string{link}); err == nil || !strings.Contains(out.String(), "node_modules/") {
		t.Fatalf("expected missing Node exclusion, got %v and %s", err, out.String())
	}
}

func TestCheckNestedProjects(t *testing.T) {
	dir := t.TempDir()
	for _, marker := range []string{"apps/web/package.json", "apps/web/go.mod", "apps/api/package.json"} {
		path := filepath.Join(dir, marker)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	original := checkFile
	t.Cleanup(func() { checkFile = original })
	checkFile = "custom.dockerignore"
	path := filepath.Join(dir, checkFile)
	if err := os.WriteFile(path, []byte(".env\n*.pem\n*.key\nnode_modules/\nbin/\n*.test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c, out, _ := newTestCmd()
	if err := checkCmd.RunE(c, []string{dir}); err == nil {
		t.Errorf("root-only rules passed for nested projects:\n%s", out)
	}
	for _, want := range []string{
		"apps/web/.env",
		"apps/web/dibo-check.key",
		"apps/web/dibo-check.pem",
		"apps/web/node_modules/dibo-check/index.js",
		"apps/web/bin/dibo-check",
		"apps/api/node_modules/dibo-check/index.js",
	} {
		if strings.Count(out.String(), `"`+want+`"`) != 1 {
			t.Errorf("expected one issue for %q in %q", want, out.String())
		}
	}

	if err := os.WriteFile(path, []byte("**/.env\n**/*.pem\n**/*.key\napps/*/node_modules/\napps/web/bin/\napps/web/*.test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c, out, _ = newTestCmd()
	if err := checkCmd.RunE(c, []string{dir}); err != nil {
		t.Fatalf("expected project-relative rules to pass: %v\n%s", err, out)
	}
}
