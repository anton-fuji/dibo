package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/anton-fuji/dibo/internal/dockerignore"
	"github.com/spf13/cobra"
)

func newExplainCmd() *cobra.Command {
	var contextDir, file string
	cmd := &cobra.Command{
		Use:   "explain <path> [path...]",
		Short: "Explain whether paths are excluded by .dockerignore rules",
		Long: "Report the rule that last changed each path's exclusion status. " +
			"Paths are relative to the build context and do not need to exist.",
		Args:         cobra.MinimumNArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			ignorePath := file
			if !filepath.IsAbs(ignorePath) {
				ignorePath = filepath.Join(contextDir, ignorePath)
			}
			rules, err := dockerignore.Load(ignorePath)
			if errors.Is(err, fs.ErrNotExist) && !cmd.Flags().Changed("file") {
				rules, err = dockerignore.Parse(strings.NewReader(""))
			}
			if err != nil {
				return err
			}
			for _, path := range args {
				excluded, rule, err := rules.Explain(path)
				if err != nil {
					return err
				}
				status := "included"
				if excluded {
					status = "excluded"
				}
				if rule == nil {
					_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t(no rule changed the result)\n", path, status)
				} else {
					_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s:%d\t%s\n", path, status, ignorePath, rule.Line, rule.Text)
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&contextDir, "context", "C", ".", "build context directory")
	cmd.Flags().StringVarP(&file, "file", "f", dockerignore.Filename, "ignore file relative to the context")
	return cmd
}

func init() {
	rootCmd.AddCommand(newExplainCmd())
}
