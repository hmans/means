package cli

import (
	"fmt"

	"github.com/hmans/means/collection"
	"github.com/spf13/cobra"
)

func (o *options) writeCount(cmd *cobra.Command, c *collection.Collection, options collection.SearchOptions) error {
	result, err := c.Count(cmd.Context(), options)
	if err != nil {
		return err
	}
	if !o.json && len(result.Diagnostics) > 0 {
		if err := writeTerminal(cmd.ErrOrStderr(), renderDiagnostics(result.Diagnostics)); err != nil {
			return err
		}
	}
	return o.write(cmd.OutOrStdout(), result, fmt.Sprintln(result.Count))
}
