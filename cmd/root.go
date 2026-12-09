// Package cmd defines the dibo command line interface.
package cmd

import (
	"fmt"
	"os"
	"runtime/debug"
	"strings"

	"github.com/anton-fuji/dibo/internal/templates"
	"github.com/spf13/cobra"
)

var (
	version       = "dev"
	readBuildInfo = debug.ReadBuildInfo
)

func resolvedVersion() string {
	if version != "dev" {
		return version
	}

	buildInfo, ok := readBuildInfo()
	if !ok || buildInfo.Main.Path != "github.com/anton-fuji/dibo" {
		return version
	}

	buildVersion := buildInfo.Main.Version
	if buildVersion == "" || buildVersion == "(devel)" {
		return version
	}
	return buildVersion
}

var rootCmd = &cobra.Command{
	Use:     "dibo",
	Short:   "dibo is a CLI tool to generate .dockerignore files",
	Long:    `dibo (dockerignore boilerplates) helps you easily access .dockerignore boilerplates.`,
	Version: resolvedVersion(),
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// templateNames provides shell completion for template-name arguments,
// omitting names already present on the command line.
func templateNames(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	items, err := templates.Catalog()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}
	used := make(map[string]struct{}, len(args))
	for _, a := range args {
		used[strings.ToLower(a)] = struct{}{}
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		name := strings.ToLower(item.Name)
		if _, dup := used[name]; dup || len(toComplete) > len(item.Name) ||
			!strings.EqualFold(item.Name[:len(toComplete)], toComplete) {
			continue
		}
		// Some shells filter candidates again using a case-sensitive prefix.
		candidate := toComplete + item.Name[len(toComplete):]
		if item.Description != "" {
			candidate += "\t" + item.Description
		}
		out = append(out, candidate)
	}
	return out, cobra.ShellCompDirectiveNoFileComp
}

func completeDirectory(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
	if len(args) != 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return nil, cobra.ShellCompDirectiveFilterDirs
}

func init() {
	rootCmd.SetVersionTemplate(`{{with .Name}}{{printf "%s " .}}{{end}}{{printf "%s\n" .Version}}`)
	rootCmd.AddCommand(&cobra.Command{
		Use:               "version",
		Short:             "Print the dibo version",
		Args:              cobra.NoArgs,
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root := cmd.Root()
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n", root.Name(), root.Version)
			return err
		},
	})
}
