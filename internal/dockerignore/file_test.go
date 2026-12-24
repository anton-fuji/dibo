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
		before string
		want   string
	}{
		{"no newline", ".env", ".env\n" + body},
		{"LF", ".env\n", ".env\n" + body},
		{"CRLF", ".env\r\n", ".env\r\n" + body},
		{"empty", "", body},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), Filename)
			if err := os.WriteFile(path, []byte(tt.before), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := Write(path, body, Append); err != nil {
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
