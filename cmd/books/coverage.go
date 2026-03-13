package books

import (
	"github.com/spf13/cobra"
	"github.com/lumiere/openbd-cli/cmd"
	"github.com/lumiere/openbd-cli/internal/output"
)

func newCoverageCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "coverage",
		Short: "List all ISBNs in the database",
		Long:  "Returns a JSON array of all ISBNs covered by OpenBD. Warning: very large response.",
		RunE: func(c *cobra.Command, args []string) error {
			cl := cmd.LoadClient()
			result, err := cl.GetCoverage()
			if err != nil {
				cmd.HandleError(err)
			}
			output.Print(result, cmd.Pretty())
			return nil
		},
	}
	return c
}
