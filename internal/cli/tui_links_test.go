package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/hmans/means/collection"
)

func linkBrowser(t *testing.T) *tuiModel {
	t.Helper()
	c, err := collection.InitConfig(t.TempDir(), []byte(`---
schema:
  properties:
    parent: {x-means-ref: true}
    related:
      type: array
      items: {x-means-ref: true}
app:
  views:
    - title: Focus
      filter: id == "alpha"
---
`))
	if err != nil {
		t.Fatal(err)
	}
	for id, fields := range map[string]string{
		"alpha": "parent: beta, related: [missing], plain: gamma",
		"beta":  "parent: gamma, values: [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12]",
		"gamma": "parent: alpha",
	} {
		source := "---\nid: " + id + "\ntitle: Document " + id + "\ndata: {" + fields + "}\n---\n[[gamma]]\n" + strings.Repeat("Paragraph.\n\n", 30)
		if err := os.WriteFile(filepath.Join(c.Path(), id+".md"), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	m := newTUIModel(c.Path())
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 26})
	tuiRun(t, m, m.Init())
	return m
}

func TestTUILinksNavigation(t *testing.T) {
	m := linkBrowser(t)
	cmd, err := m.selectView("Focus")
	if err != nil {
		t.Fatal(err)
	}
	tuiRun(t, m, cmd)
	tuiPress(m, '/')
	m.Update(tea.PasteMsg{Content: "alpha"})
	tuiPress(m, tea.KeyEnter)
	tuiPress(m, tea.KeyTab)
	tuiPress(m, tea.KeyTab)
	tuiPress(m, tea.KeyDown)
	if len(m.docs) != 1 || m.offset != 1 {
		t.Fatal("expected a scrolled, filtered preview")
	}
	tuiRun(t, m, tuiPress(m, 'l'))
	text := ansi.Strip(m.View().Content)
	for _, want := range []string{"Find a link", "Links / alpha", "Outgoing beta /parent Document beta", "Incoming gamma /parent Document gamma", "(unresolved) missing /related/0"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in %s", want, text)
		}
	}
	if len(m.choices) != 3 {
		t.Fatal("included unmarked data or Markdown links")
	}
	tuiPress(m, tea.KeyDown)
	tuiPress(m, tea.KeyEnter)
	if m.mode != "links" || m.previewHit.ID != "alpha" {
		t.Fatal("followed unresolved link")
	}
	tuiPress(m, tea.KeyUp)
	tuiPress(m, tea.KeyEnter)
	if m.previewHit.ID != "beta" || !m.previewFocus || m.dataFocus || !strings.Contains(ansi.Strip(m.View().Content), "Document beta") {
		t.Fatal("did not open filtered-out target")
	}
	tuiPress(m, tea.KeyTab)
	if !m.dataFocus {
		t.Fatal("Tab did not select linked data")
	}
	tuiRun(t, m, tuiPress(m, 'l'))
	tuiPress(m, tea.KeyEnter)
	if m.previewHit.ID != "gamma" {
		t.Fatal("second hop failed")
	}
	tuiPress(m, tea.KeyEsc)
	if m.previewHit.ID != "beta" || !m.dataFocus {
		t.Fatal("lost parent focus")
	}
	tuiPress(m, tea.KeyEsc)
	if m.previewHit.ID != "alpha" || !m.previewFocus || m.dataFocus || m.offset != 1 || m.view != "Focus" || m.query != "alpha" || len(m.docs) != 1 || !m.geometry().split {
		t.Fatal("back did not restore original selection, search, view and scroll")
	}
}

func TestTUILinksMouseAndRefresh(t *testing.T) {
	m := linkBrowser(t)
	m.Update(tea.WindowSizeMsg{Width: 48, Height: 16})
	old := tuiPress(m, 'l')()
	tuiPress(m, tea.KeyEsc)
	tuiRun(t, m, tuiClickButton(t, m, "l"))
	m.Update(old)
	m.Update(tea.PasteMsg{Content: "incoming"})
	if len(m.choices) != 1 {
		t.Fatal("stale scan or picker filter failed")
	}
	g := m.geometry()
	tuiRun(t, m, tuiClick(m, g.body.x+2, g.body.y+1))
	if m.previewHit.ID != "gamma" || m.mode != "documents" {
		t.Fatal("mouse did not open backlink")
	}
	tuiClickButton(t, m, "esc")
	if m.previewHit.ID != "alpha" || m.previewFocus {
		t.Fatal("mouse did not return to list")
	}
	tuiRun(t, m, tuiPress(m, 'l'))
	tuiPress(m, tea.KeyEnter)
	if err := os.Remove(filepath.Join(m.path, "beta.md")); err != nil {
		t.Fatal(err)
	}
	tuiPollNow(t, m)
	if m.previewHit.ID != "alpha" || len(m.trail) != 0 {
		t.Fatal("deleted target still open")
	}
	tuiRun(t, m, tuiPress(m, 'l'))
	if !strings.Contains(m.choices[0].label, "unresolved") {
		t.Fatal("missing target not marked")
	}
	tuiPress(m, 'g')
	if err := os.Remove(filepath.Join(m.path, "gamma.md")); err != nil {
		t.Fatal(err)
	}
	tuiPollNow(t, m)
	if m.pickerQuery != "g" || len(m.allChoices) != 2 {
		t.Fatal("picker lost input or kept stale backlink")
	}
	if err := os.Remove(filepath.Join(m.path, "alpha.md")); err != nil {
		t.Fatal(err)
	}
	tuiPollNow(t, m)
	if m.mode != "documents" || m.previewHit.ID != "" || tuiPress(m, 'l') != nil {
		t.Fatal("stale picker after source removal")
	}
}

func TestTUILinksEmpty(t *testing.T) {
	c := tuiTestCollection(t)
	tuiCreate(t, c, "No links", nil)
	m := newTUIModel(c.Path())
	tuiRun(t, m, m.Init())
	tuiRun(t, m, tuiPress(m, 'l'))
	if len(m.choices) != 0 || !strings.Contains(ansi.Strip(m.View().Content), "No links for this document.") {
		t.Fatal("expected empty picker")
	}
	tuiPress(m, tea.KeyEsc)
	if m.mode != "documents" {
		t.Fatal("Esc did not close picker")
	}
}

func TestTUILinksRefreshInView(t *testing.T) {
	m := linkBrowser(t)
	cmd, err := m.selectView("Focus")
	if err != nil {
		t.Fatal(err)
	}
	tuiRun(t, m, cmd)
	tuiRun(t, m, tuiPress(m, 'l'))
	tuiPress(m, tea.KeyDown)
	tuiPress(m, tea.KeyDown)
	if err := os.WriteFile(filepath.Join(m.path, "delta.md"), []byte("---\nid: delta\ntitle: Delta\ndata: {parent: alpha}\n---\n"), 0600); err != nil {
		t.Fatal(err)
	}
	tuiPollNow(t, m)
	if len(m.choices) != 4 || !strings.Contains(m.choices[m.choice].label, "gamma") {
		t.Fatalf("lost selected backlink: %+v", m.choices)
	}
	tuiPress(m, tea.KeyEnter)
	if m.previewHit.ID != "gamma" {
		t.Fatal("did not follow selected backlink")
	}
	if err := os.WriteFile(filepath.Join(m.path, "gamma.md"), []byte("---\nid: gamma\ntitle: Renamed\ndata: {}\n---\n"), 0600); err != nil {
		t.Fatal(err)
	}
	tuiPollNow(t, m)
	if !strings.Contains(ansi.Strip(m.View().Content), "Renamed") {
		t.Fatal("stale linked document")
	}
	tuiPress(m, '/')
	if m.mode != "search" || len(m.trail) != 0 || m.previewHit.ID != "alpha" || m.view != "Focus" {
		t.Fatal("search did not return to original view")
	}
}

func TestTUILinksRefreshScroll(t *testing.T) {
	for _, view := range []string{"All documents", "Focus"} {
		for _, deleted := range []string{"gamma", "alpha"} {
			t.Run(view+"/"+deleted, func(t *testing.T) {
				m := linkBrowser(t)
				cmd, err := m.selectView(view)
				if err != nil {
					t.Fatal(err)
				}
				tuiRun(t, m, cmd)
				follow := func() {
					tuiRun(t, m, tuiPress(m, 'l'))
					tuiPress(m, tea.KeyEnter)
				}

				follow()
				m.move(2)
				tuiPress(m, tea.KeyTab)
				m.move(1)
				checkBeta := func() {
					t.Helper()
					if m.previewHit.ID != "beta" || !m.dataFocus || m.offset != 2 || m.dataOffset != 1 {
						t.Fatalf("preview %q, data focus %v, offsets %d/%d", m.previewHit.ID, m.dataFocus, m.offset, m.dataOffset)
					}
				}
				checkBeta()
				if deleted == "gamma" {
					follow()
					tuiPress(m, tea.KeyEsc)
					checkBeta()
					follow()
					m.move(8)
				}
				if err := os.Remove(filepath.Join(m.path, deleted+".md")); err != nil {
					t.Fatal(err)
				}
				tuiPollNow(t, m)
				checkBeta()
			})
		}
	}
}

func TestTUILinksDuringViewEvaluation(t *testing.T) {
	m := linkBrowser(t)
	m.move(1)
	cmd, err := m.selectView("Focus")
	if err != nil {
		t.Fatal(err)
	}
	tuiRun(t, m, tuiPress(m, 'l'))
	tuiRun(t, m, cmd)
	if m.mode != "links" || m.linkSource != "alpha" || len(m.choices) != 3 {
		t.Fatalf("expected links for new selection, got %s for %q with %d links", m.mode, m.linkSource, len(m.choices))
	}
}
