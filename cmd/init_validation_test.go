package cmd

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitRejectsUnknownTemplatesBeforeWriting(t *testing.T) {
	t.Cleanup(func() { resetInitFlags(defaultOutput) })
	for _, mode := range []string{"create", "force", "append"} {
		t.Run(mode, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), defaultOutput)
			resetInitFlags(target)
			initForce, initAppend = mode == "force", mode == "append"
			const original = ".env\n"
			if mode != "create" {
				if err := os.WriteFile(target, []byte(original), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			c, _, _ := newTestCmd()
			err := initCmd.RunE(c, []string{"Go", "Secretz"})
			if err == nil || !strings.Contains(err.Error(), "Secretz") {
				t.Errorf("expected an error naming Secretz, got %v", err)
			}
			content, err := os.ReadFile(target)
			if mode == "create" {
				if !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("expected no output file, got read error %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if string(content) != original {
				t.Error("existing .dockerignore was modified")
			}
		})
	}
}
