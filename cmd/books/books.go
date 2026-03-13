package books

import "github.com/spf13/cobra"

// NewCmd returns the "books" parent command.
func NewCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "books",
		Short: "OpenBD book lookup commands",
	}
	c.AddCommand(newGetCmd())
	c.AddCommand(newCoverageCmd())
	c.AddCommand(newSchemaCmd())
	return c
}
