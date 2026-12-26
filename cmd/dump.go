package cmd

import (
	"bytes"
	"fmt"

	"github.com/anton-fuji/dibo/internal/templates"
	"github.com/spf13/cobra"
)

var dumpCmd = &cobra.Command{
	Use:               "dump [templates...]",
	Short:             "Dump templates to stdout",
	Args:              cobra.MinimumNArgs(1),
	ValidArgsFunction: templateNames,
	RunE: func(cmd *cobra.Command, args []string) error {
		var out bytes.Buffer
		for _, arg := range args {
			content, canonical, err := templates.Read(arg)
			if err != nil {
				return err
			}
			fmt.Fprintf(&out, "### %s ###\n%s\n", canonical, content)
		}
		_, err := out.WriteTo(cmd.OutOrStdout())
		return err
	},
}

func init() {
	rootCmd.AddCommand(dumpCmd)
}
