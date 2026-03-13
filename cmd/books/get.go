package books

import (
	"github.com/spf13/cobra"
	"github.com/lumiere/openbd-cli/cmd"
	"github.com/lumiere/openbd-cli/internal/output"
)

func newGetCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "get [isbn...]",
		Short: "Get book info by ISBN(s)",
		Long: `Retrieve bibliographic information for one or more ISBNs.
Returns null for ISBNs not found in the database.

Examples:
  openbd-cli books get 9784780802047
  openbd-cli books get 9784780802047 9784873117386 --pretty`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			cl := cmd.LoadClient()
			result, err := cl.GetBooks(args)
			if err != nil {
				cmd.HandleError(err)
			}
			output.Print(result, cmd.Pretty())
			return nil
		},
	}
	return c
}
