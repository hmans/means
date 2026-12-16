package cli

import (
	"context"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/hmans/means/collection"
)

// A linked preview leaves the document list, its filters and its selection intact.
type tuiVisit struct {
	target                  string
	offset, dataOffset      int
	previewFocus, dataFocus bool
}

type tuiLinksLoaded struct {
	request uint64
	refs    *collection.RefsResult
	err     error
}

func (m *tuiModel) openLinks() tea.Cmd {
	id := m.previewHit.ID
	if id == "" || (m.mode == "links" && m.linkSource != "" && id != m.linkSource) {
		m.mode = "documents"
		return nil
	}
	if m.mode != "links" {
		m.pickerQuery, m.linkSelection = "", ""
		m.linkSource = ""
	} else if len(m.choices) > 0 {
		m.linkSelection = m.choices[m.choice].label
	}
	m.mode = "links"
	m.allChoices = nil
	m.filterChoices(m.pickerQuery)
	m.linkStatus = "Loading links…"
	m.linkRequest++
	if m.evaluating {
		// The pending view evaluation will reopen Links for the new snapshot.
		return nil
	}
	// Bind a new picker only once the view has selected its document.
	m.linkSource = id
	request, path := m.linkRequest, m.path
	return func() tea.Msg {
		c, err := collection.Load(path)
		if err != nil {
			return tuiLinksLoaded{request: request, err: err}
		}
		refs, err := c.Refs(context.Background(), id)
		return tuiLinksLoaded{request: request, refs: refs, err: err}
	}
}

func (m *tuiModel) showLinks(msg tuiLinksLoaded) {
	if m.mode != "links" || msg.request != m.linkRequest {
		return
	}
	if msg.err != nil {
		m.linkStatus = "Cannot load links: " + terminalCell(msg.err.Error())
		return
	}
	if msg.refs.ID != m.previewHit.ID {
		m.mode = "documents"
		return
	}
	add := func(direction string, refs []collection.Reference) {
		for _, ref := range refs {
			label := fmt.Sprintf("%s  %s  %s  %s", direction, ref.ID, ref.Field, ref.Title)
			if ref.Unresolved {
				label = fmt.Sprintf("%s  (unresolved)  %s  %s", direction, ref.ID, ref.Field)
			}
			m.allChoices = append(m.allChoices, tuiChoice{label: terminalCell(label), value: ref})
		}
	}
	add("Outgoing", msg.refs.Outgoing)
	add("Incoming", msg.refs.Incoming)
	m.linkStatus = "No links for this document."
	m.filterChoices(m.pickerQuery)
	for i, choice := range m.choices {
		if choice.label == m.linkSelection {
			m.choice = i
			m.choiceTop = tuiKeepVisible(i, m.choiceTop, m.pickerHeight(), len(m.choices))
			break
		}
	}
}

func (m *tuiModel) linkedDocument(id string) (collection.SearchHit, bool) {
	for _, hit := range m.all {
		if hit.ID == id {
			return hit, true
		}
	}
	return collection.SearchHit{}, false
}

func (m *tuiModel) followLink(ref collection.Reference) {
	if ref.Unresolved {
		return
	}
	if _, ok := m.linkedDocument(ref.ID); !ok {
		// The collection changed after the loaded snapshot.
		m.linkStatus = "Target unavailable. Press Esc and r to reload."
		m.allChoices = nil
		m.filterChoices("")
		return
	}
	m.trail = append(m.trail, tuiVisit{ref.ID, m.offset, m.dataOffset, m.previewFocus, m.dataFocus})
	m.mode, m.previewFocus, m.dataFocus = "documents", true, false
	m.offset, m.dataOffset = 0, 0
	m.renderPreview()
}

func (m *tuiModel) popLink() {
	last := len(m.trail) - 1
	visit := m.trail[last]
	m.trail = m.trail[:last]
	m.previewFocus, m.dataFocus = visit.previewFocus, visit.dataFocus
	m.offset, m.dataOffset = visit.offset, visit.dataOffset
}

func (m *tuiModel) backLink() {
	m.popLink()
	m.renderPreview()
}
