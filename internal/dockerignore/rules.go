package dockerignore

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/moby/patternmatcher"
	"github.com/moby/patternmatcher/ignorefile"
)

// Rule identifies a pattern in the source ignore file.
type Rule struct {
	Line int
	Text string
}

// Rules evaluates paths against a .dockerignore file. A Rules value is used
// serially because the underlying matcher compiles patterns on demand.
type Rules struct {
	patterns []compiledRule
}

type compiledRule struct {
	source  Rule
	include bool
	matcher *patternmatcher.PatternMatcher
}

// Load opens and parses an ignore file.
func Load(path string) (*Rules, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	rules, err := Parse(f)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return rules, nil
}

// Parse reads Docker patterns and retains their original line numbers.
func Parse(input io.Reader) (*Rules, error) {
	rules := &Rules{}
	scanner := bufio.NewScanner(input)
	for line := 1; scanner.Scan(); line++ {
		raw := scanner.Text()
		text := raw
		if line > 1 {
			// The Docker reader strips a BOM only on the first line.
			text = "\n" + raw
		}
		patterns, err := ignorefile.ReadAll(strings.NewReader(text))
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if len(patterns) == 0 || patterns[0] == "." {
			continue
		}
		include := strings.HasPrefix(patterns[0], "!")
		if include {
			// A Docker exception can only match a path that is already excluded.
			patterns = append([]string{"**"}, patterns...)
		}
		matcher, err := patternmatcher.New(patterns)
		if err != nil {
			return nil, fmt.Errorf("line %d (%q): %w", line, raw, err)
		}
		rules.patterns = append(rules.patterns, compiledRule{
			source:  Rule{Line: line, Text: strings.TrimPrefix(raw, "\ufeff")},
			include: include,
			matcher: matcher,
		})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return rules, nil
}

func contextPath(path string) (string, error) {
	if !filepath.IsLocal(path) || filepath.Clean(path) == "." {
		return "", fmt.Errorf("%q must name a path inside the build context", path)
	}
	return filepath.ToSlash(filepath.Clean(path)), nil
}

// Excluded reports whether the rules exclude a context-relative path.
func (r *Rules) Excluded(path string) (bool, error) {
	excluded, _, err := r.Explain(path)
	return excluded, err
}

// Explain reports the verdict and the last rule that changed it, if any.
func (r *Rules) Explain(path string) (excluded bool, reason *Rule, err error) {
	path, err = contextPath(path)
	if err != nil {
		return false, nil, err
	}
	for _, pattern := range r.patterns {
		if pattern.include != excluded {
			continue
		}
		next, err := pattern.matcher.MatchesOrParentMatches(path)
		if err != nil {
			return false, nil, fmt.Errorf("line %d (%q): %w", pattern.source.Line, pattern.source.Text, err)
		}
		if next != excluded {
			excluded = next
			reason = &pattern.source
		}
	}
	return excluded, reason, nil
}
