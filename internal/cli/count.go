package cli

import (
	"fmt"
	"strconv"
	"strings"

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

func (o *options) writeGroups(cmd *cobra.Command, c *collection.Collection, options collection.SearchOptions, fields []string) error {
	if len(fields) != 1 {
		return fmt.Errorf("--group-by accepts one field")
	}
	raw := fields[0]
	field, ok := cliField(raw)
	if !ok || strings.HasPrefix(raw, "-") || strings.Contains(raw, ",") || terminalCell(raw) != raw {
		return fmt.Errorf("invalid --group-by field %q: use a data path, @id, @title, @created_at or @updated_at", raw)
	}
	result, err := c.GroupBy(cmd.Context(), options, field)
	if err != nil {
		return err
	}
	w := cmd.OutOrStdout()
	if o.json {
		return o.write(w, result, "")
	}
	rows := make([][]string, len(result.Groups))
	for i, group := range result.Groups {
		rows[i] = []string{valueLabel(group.Value), strconv.Itoa(group.Count)}
	}
	return writeTerminal(w, documentTable(w, rows, result.Diagnostics, false, "groups", "VALUE", "COUNT"))
}
