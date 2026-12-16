package cli

import (
	"github.com/hmans/means/collection"
	"github.com/spf13/cobra"
)

func newRefsCommand(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "refs <id>",
		Short: "Show outgoing references and incoming backlinks",
		Long: `Show direct links marked by x-means-ref in the collection schema.
Each row gives the other document's ID, the source field as a JSON Pointer
under data, and the other document's title. Unresolved targets remain visible. Markdown
links are ignored. Use this offline check before deleting a document.
JSON returns id, outgoing, incoming and diagnostics. Each link has field, id
and title, or unresolved:true in place of title. Malformed files and duplicate
IDs are reported separately. An invalid, missing, malformed or duplicate
requested document fails with exit 1. An empty result succeeds.`,
		Example: `  means refs abc12
  means refs wmayv --path ./issues --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := opts.loadCollection()
			if err != nil {
				return err
			}
			result, err := c.Refs(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			if opts.json {
				return opts.write(w, result, "")
			}
			var rows [][]string
			add := func(direction string, refs []collection.Reference) {
				for _, ref := range refs {
					title := terminalCell(ref.Title)
					if ref.Unresolved {
						title = "(unresolved)"
					}
					rows = append(rows, []string{ref.ID, direction, terminalCell(ref.Field), title})
				}
			}
			add("Outgoing", result.Outgoing)
			add("Incoming", result.Incoming)
			return writeTerminal(w, documentTable(w, rows, result.Diagnostics, false, "references", "ID", "DIRECTION", "FIELD", "TITLE"))
		},
	}
}
