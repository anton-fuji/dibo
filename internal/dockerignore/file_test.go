package dockerignore

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAppendSeparatesRules(t *testing.T) {
	const body = "### Go ###\nbin/\n"
	for _, tt := range []struct {
		name   string
		mode   os.FileMode
		before string
		want   string
	}{
		{"no newline", 0o600, ".env", ".env\n" + body},
		{"write only", 0o200, ".env", ".env\n" + body},
		{"LF", 0o600, ".env\n", ".env\n" + body},
		{"CRLF", 0o600, ".env\r\n", ".env\r\n" + body},
		{"empty", 0o600, "", body},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), Filename)
			if err := os.WriteFile(path, []byte(tt.before), tt.mode); err != nil {
				t.Fatal(err)
			}
			if err := Write(path, body, Append); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(path, 0o600); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
