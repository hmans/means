package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"

	"charm.land/glamour/v2"
	"charm.land/glamour/v2/styles"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
	"github.com/hmans/means/collection"
	"go.yaml.in/yaml/v3"
)

func terminalWidth(w io.Writer) int {
	if f, ok := w.(interface{ Fd() uintptr }); ok {
		if width, _, err := term.GetSize(f.Fd()); err == nil && width > 0 {
			return width
		}
	}
	return 80
}

func writeTerminal(w io.Writer, text string) error {
	profile := colorprofile.NoTTY
	if f, ok := w.(interface{ Fd() uintptr }); ok && term.IsTerminal(f.Fd()) && os.Getenv("NO_COLOR") == "" {
		profile = colorprofile.Detect(w, os.Environ())
	}
	_, err := io.WriteString(&colorprofile.Writer{Forward: w, Profile: profile}, text)
	return err
}

// Titles and diagnostic paths are plain text, even when stored with newlines
// or terminal escape sequences. Keep them from changing the table layout.
func terminalCell(text string) string {
	return strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, ansi.Strip(text))), " ")
}

func valueJSON(value any) string {
	data, _ := json.Marshal(value) // Collection data is already JSON-compatible.
	return string(data)
}

// Ordinary strings read as labels. Retain JSON notation for empty strings,
// significant whitespace, and strings that could be mistaken for typed values.
func valueLabel(value any) string {
	if text, ok := value.(string); ok && text != "" && terminalCell(text) == text && !json.Valid([]byte(text)) {
		return text
	}
	return valueJSON(value)
}

func documentTable(w io.Writer, rows [][]string, diagnostics []collection.Diagnostic, more bool, noun string, headers ...string) string {
	if len(headers) == 0 {
		headers = []string{"ID", "TITLE"}
	}
	var out strings.Builder
	if len(rows) == 0 {
		out.WriteString("No " + noun + ".\n")
	} else {
		idColumn := slices.Index(headers, "ID")
		idWidth := 2
		if idColumn >= 0 {
			for _, row := range rows {
				idWidth = max(idWidth, ansi.StringWidth(row[idColumn]))
			}
		}
		width := terminalWidth(w)
		idWidth = min(idWidth, max(2, width/3))
		t := table.New().Headers(headers...).Rows(rows...).Width(width).
			Border(lipgloss.RoundedBorder()).BorderColumn(false).
			BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("240"))).
			StyleFunc(func(row, col int) lipgloss.Style {
				style := lipgloss.NewStyle().Padding(0, 1)
				if col == idColumn {
					style = style.Width(idWidth + 2)
				}
				if headers[col] == "SCORE" {
					style = style.Width(8).Align(lipgloss.Right)
				}
				if row == table.HeaderRow {
					return style.Bold(true).Foreground(lipgloss.Color("99"))
				}
				if col == idColumn {
					return style.Foreground(lipgloss.Color("37"))
				}
				return style
			})
		rendered := t.String()
		// Lip Gloss can fit the cells exactly but clip the two side borders.
		// Reserve their width only when the top right corner was lost.
		top, _, _ := strings.Cut(rendered, "\n")
		if width > 2 && !strings.Contains(top, lipgloss.RoundedBorder().TopRight) {
			rendered = t.Width(width - 2).String()
		}
		out.WriteString(rendered + "\n")
	}
	if len(diagnostics) > 0 {
		out.WriteString("\n" + renderDiagnostics(diagnostics))
	}
	if more {
		out.WriteString("More " + noun + " available; increase --limit or use --limit 0.\n")
	}
	return out.String()
}

func renderDiagnostics(diagnostics []collection.Diagnostic) string {
	var out strings.Builder
	out.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("203")).Render("Diagnostics") + "\n")
	for _, d := range diagnostics {
		out.WriteString(terminalCell(d.Path) + ": " + terminalCell(d.Error) + "\n")
	}
	return out.String()
}

func renderDocument(w io.Writer, doc *collection.Document) (string, error) {
	return renderDocumentWidth(terminalWidth(w), doc)
}

func renderPreviewData(width int, value any) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	// Decode JSON as YAML nodes to keep exact numbers and string types.
	var node yaml.Node
	if err := yaml.Unmarshal(data, &node); err != nil {
		return "", err
	}
	var blockStyle func(*yaml.Node)
	blockStyle = func(n *yaml.Node) {
		n.Style = 0
		if n.Kind == yaml.ScalarNode && n.Tag == "!!str" && n.Value == "<<" {
			n.Style = yaml.DoubleQuotedStyle
		}
		for _, child := range n.Content {
			blockStyle(child)
		}
	}
	blockStyle(&node)
	var out bytes.Buffer
	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	if err := encoder.Encode(&node); err != nil {
		return "", err
	}
	if err := encoder.Close(); err != nil {
		return "", err
	}
	data = out.Bytes()
	width = max(1, width)
	theme := styles.DarkStyleConfig
	margin := uint(0)
	theme.Document.Margin = &margin
	theme.Document.BlockPrefix = ""
	theme.Document.BlockSuffix = ""
	theme.CodeBlock.Margin = &margin
	rendered := string(data)
	fence := "```"
	for strings.Contains(rendered, fence) {
		fence += "`"
	}
	renderer, err := glamour.NewTermRenderer(glamour.WithStyles(theme), glamour.WithWordWrap(width))
	if err == nil {
		if highlighted, err := renderer.Render(fence + "yaml\n" + string(data) + "\n" + fence + "\n"); err == nil {
			rendered = strings.Trim(highlighted, "\n")
		}
	}
	return rendered, nil
}

func renderDocumentWidth(width int, doc *collection.Document) (string, error) {
	width = max(1, min(80, width))
	return renderDocumentLayout(width, doc, false)
}

func renderDocumentLayout(width int, doc *collection.Document, preview bool) (string, error) {
	width = max(1, width)
	theme := styles.DarkStyleConfig
	if preview {
		margin := uint(0)
		theme.Document.Margin = &margin
	}
	// BlockPrefix inherits the paragraph color. Prefix uses the item's own
	// style, so the bullet can be colored without coloring the whole list.
	accent := "37"
	theme.Item.BlockPrefix = ""
	theme.Item.Prefix = "• "
	theme.Item.Color = &accent
	renderer, err := glamour.NewTermRenderer(glamour.WithStyles(theme), glamour.WithWordWrap(width))
	if err != nil {
		return "", err
	}
	body, err := renderer.Render(ansi.Strip(doc.Body))
	if err != nil {
		return "", err
	}
	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("99")).Width(width).Render(terminalCell(doc.Frontmatter["title"].(string)))
	id := lipgloss.NewStyle().Foreground(lipgloss.Color("37")).Render(doc.ID)
	if preview {
		id = ansi.Truncate(tuiAccent.Render(doc.ID), width, "")
		titleWidth := width - ansi.StringWidth(id) - 1
		text := terminalCell(doc.Frontmatter["title"].(string))
		if titleWidth < 1 {
			return strings.Repeat(" ", width-ansi.StringWidth(id)) + id + "\n" + tuiTitle.Width(width).Render(text) + "\n" + body, nil
		}
		lines := strings.Split(tuiTitle.Width(titleWidth).Render(text), "\n")
		lines[0] += strings.Repeat(" ", width-ansi.StringWidth(lines[0])-ansi.StringWidth(id)) + id
		return strings.Join(lines, "\n") + "\n" + body, nil
	}
	return title + "\n" + id + "\n" + body, nil
}
