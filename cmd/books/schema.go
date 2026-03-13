package books

import (
	"github.com/spf13/cobra"
	"github.com/lumiere/openbd-cli/cmd"
	"github.com/lumiere/openbd-cli/internal/output"
)

func newSchemaCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "schema",
		Short: "Get the JSON schema for /get response",
		RunE: func(c *cobra.Command, args []string) error {
			cl := cmd.LoadClient()
			result, err := cl.GetSchema()
			if err != nil {
				cmd.HandleError(err)
			}
			output.Print(result, cmd.Pretty())
			return nil
		},
	}
	return c
}
