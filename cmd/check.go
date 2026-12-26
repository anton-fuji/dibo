package cmd

import (
	"fmt"
	"path"
	"path/filepath"

	"github.com/anton-fuji/dibo/internal/dockerignore"
	"github.com/anton-fuji/dibo/internal/project"
	"github.com/spf13/cobra"
)

var checkFile string

// Each path represents an artifact commonly excluded for that project type.
var requiredPaths = map[string][]string{
	"C":      {"build/dibo-check", "CMakeFiles/dibo-check", "dibo-check.o"},
	"Dart":   {".dart_tool/dibo-check", "build/dibo-check"},
	"Elixir": {"_build/dibo-check", "deps/dibo-check"},
	"Go":     {"bin/dibo-check", "dibo-check.test"},
	"Node":   {"node_modules/dibo-check/index.js"},
	"Python": {"__pycache__/dibo-check.pyc", ".venv/dibo-check"},
	"Ruby":   {"vendor/bundle/dibo-check", "log/dibo-check.log"},
	"Rust":   {"target/dibo-check"},
	"Java":   {"target/dibo-check", "build/dibo-check"},
	"PHP":    {"vendor/dibo-check"},
	"Scala":  {"target/dibo-check"},
	"Swift":  {".build/dibo-check"},
	"dotNet": {"bin/dibo-check", "obj/dibo-check"},
}

var secretPaths = []string{".env", "dibo-check.pem", "dibo-check.key"}

var checkCmd = &cobra.Command{
	Use:               "check [directory]",
	Short:             "Check a .dockerignore for common omissions",
	Args:              cobra.MaximumNArgs(1),
	ValidArgsFunction: completeDirectory,
	SilenceUsage:      true,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := "."
		if len(args) == 1 {
			dir = args[0]
		}
		path := checkFile
		if !filepath.IsAbs(path) {
			path = filepath.Join(dir, path)
		}
		rules, err := dockerignore.Load(path)
		if err != nil {
			return err
		}

		issues := make([]string, 0)
		if err := checkPaths(rules, ".", secretPaths, "missing secret exclusion", &issues); err != nil {
			return err
		}
		detected, err := project.DetectWithEvidenceRecursive(dir)
		if err != nil {
			return err
		}
		checkedSecrets := map[string]bool{".": true}
		for _, detection := range detected {
			if !checkedSecrets[detection.Directory] {
				if err := checkPaths(rules, detection.Directory, secretPaths, "missing secret exclusion", &issues); err != nil {
					return err
				}
				checkedSecrets[detection.Directory] = true
			}
			label := detection.Template + " project: missing exclusion for"
			if err := checkPaths(rules, detection.Directory, requiredPaths[detection.Template], label, &issues); err != nil {
				return err
			}
		}

		out := cmd.OutOrStdout()
		if len(issues) == 0 {
			_, _ = fmt.Fprintf(out, "%s looks good.\n", path)
			return nil
		}
		_, _ = fmt.Fprintf(out, "%s: found %d issue(s):\n", path, len(issues))
		for _, issue := range issues {
			_, _ = fmt.Fprintf(out, "- %s\n", issue)
		}
		_, _ = fmt.Fprintln(out, "Use `dibo explain` with a path above to inspect its rules.")
		return fmt.Errorf(".dockerignore check failed")
	},
}

func checkPaths(rules *dockerignore.Rules, directory string, paths []string, label string, issues *[]string) error {
	for _, probe := range paths {
		candidate := path.Join(directory, probe)
		excluded, err := rules.Excluded(candidate)
		if err != nil {
			return fmt.Errorf("check %q: %w", candidate, err)
		}
		if !excluded {
			*issues = append(*issues, fmt.Sprintf("%s %q", label, candidate))
		}
	}
	return nil
}

func init() {
	checkCmd.Flags().StringVarP(&checkFile, "file", "f", defaultOutput, "dockerignore file to check")
	rootCmd.AddCommand(checkCmd)
}
