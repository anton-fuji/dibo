package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/anton-fuji/dibo/internal/dockerignore"
)

func TestRecursiveGenerationExcludesNestedProjectFiles(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, marker := range []string{"package.json", "apps/web/package.json", "apps/[api]/package.json", "lib/worker/go.mod"} {
		if err := os.MkdirAll(filepath.Dir(marker), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(marker, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		resetInitFlags(defaultOutput)
		detectWrite, detectRecursive, detectOutput = false, false, defaultOutput
	})
	for _, command := range []string{"init", "detect"} {
		t.Run(command, func(t *testing.T) {
			output := command + ".dockerignore"
			c, _, _ := newTestCmd()
			if command == "init" {
				resetInitFlags(output)
				initRecursive = true
				c.SetIn(strings.NewReader("y\n"))
				if err := initCmd.RunE(c, nil); err != nil {
					t.Fatal(err)
				}
			} else {
				detectWrite, detectRecursive, detectOutput = true, true, output
				if err := detectCmd.RunE(c, nil); err != nil {
					t.Fatal(err)
				}
			}
			rules, err := dockerignore.Load(output)
			if err != nil {
				t.Fatal(err)
			}
			for path, want := range map[string]bool{
				"bin/entrypoint.sh": false, "node_modules/index.js": true,
				".env": true, "apps/web/.env": true, "apps/web/server.key": true,
				"config/deploy.pem": true, "apps/web/.env.local": true,
				"apps/web/.env.example": false, ".env.sample": false,
				"apps/web/node_modules/index.js": true, "apps/[api]/node_modules/index.js": true,
				"apps/a/node_modules/index.js": false, "lib/worker/bin/server": true,
				"lib/worker/node_modules/index.js": false, "apps/web/src/index.js": false,
			} {
				got, err := rules.Excluded(path)
				if err != nil || got != want {
					t.Errorf("%s excluded = %t, want %t, error %v", path, got, want, err)
				}
			}
		})
	}
}
