// Package templates provides access to the embedded .dockerignore boilerplates.
package templates

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

const ext = ".dockerignore"

// FS holds the embedded .dockerignore templates.
//
//go:embed *.dockerignore
var FS embed.FS

// validate rejects names that could escape the embedded FS root.
func validate(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("template name is empty")
	}
	if strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") {
		return fmt.Errorf("invalid template name: %q", name)
	}
	return nil
}

// Read returns the content of a template by name (case-insensitive) along with
// its canonical name. It never reads outside the embedded template set.
func Read(name string) (content []byte, canonical string, err error) {
	if err = validate(name); err != nil {
		return nil, "", err
	}
	entries, err := fs.ReadDir(FS, ".")
	if err != nil {
		return nil, "", fmt.Errorf("read templates: %w", err)
	}
	for _, e := range entries {
		base := strings.TrimSuffix(e.Name(), ext)
		if strings.EqualFold(base, name) {
			b, rerr := FS.ReadFile(e.Name())
			if rerr != nil {
				return nil, "", fmt.Errorf("read %q: %w", base, rerr)
			}
			return b, base, nil
		}
	}
	return nil, "", fmt.Errorf("template %q not found", name)
}

// List returns all available template names, sorted.
func List() ([]string, error) {
	entries, err := fs.ReadDir(FS, ".")
	if err != nil {
		return nil, fmt.Errorf("read templates: %w", err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ext) {
			names = append(names, strings.TrimSuffix(e.Name(), ext))
		}
	}
	sort.Strings(names)
	return names, nil
}

var escapeDirectory = strings.NewReplacer(
	"[", "[[]", "*", "[*]", "?", "[?]", "!", "[!]", "#", "[#]", "\\", "\\\\",
)

// Combine scopes each template to its detected directories, defaulting to the root.
func Combine(names []string, directories map[string][]string) (result string, missing []string, err error) {
	var b strings.Builder
	seen := make(map[string]struct{})
	found := 0

	for _, name := range names {
		content, canonical, rerr := Read(name)
		if rerr != nil {
			missing = append(missing, name)
			continue
		}
		dirs, scoped := directories[canonical]
		if !scoped {
			dirs = []string{""}
		}
		prefixes := make([]string, len(dirs))
		for i, dir := range dirs {
			if dir == "" || dir == "." {
				continue
			}
			if strings.ContainsAny(dir, "\r\n") || strings.TrimLeft(dir, " \t") != dir {
				return "", nil, fmt.Errorf("cannot represent project directory %q in .dockerignore", dir)
			}
			prefixes[i] = escapeDirectory.Replace(dir) + "/"
		}
		fmt.Fprintf(&b, "### %s ###\n", canonical)
		for _, line := range strings.Split(string(content), "\n") {
			// Git may check out the embedded templates with CRLF on Windows.
			line = strings.TrimSuffix(line, "\r")
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				b.WriteString(line + "\n")
				continue
			}
			pattern, negate := strings.CutPrefix(trimmed, "!")
			if negate {
				clear(seen)
			}
			for _, prefix := range prefixes {
				rule := prefix + pattern
				if negate {
					rule = "!" + rule
				} else {
					if _, dup := seen[rule]; dup {
						continue
					}
					seen[rule] = struct{}{}
				}
				b.WriteString(rule + "\n")
			}
		}
		b.WriteString("\n")
		found++
	}

	if found == 0 {
		return "", missing, fmt.Errorf("no valid templates found")
	}
	return b.String(), missing, nil
}
