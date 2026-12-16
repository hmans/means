---
created_at: "2026-12-16T08:26:55Z"
data:
  priority: normal
  related:
    - wmayv
  status: done
  tags:
    - 0.8.0
  type: feature
id: 1repy
title: Navigate document references in the TUI
updated_at: "2026-12-16T10:43:14Z"
---
Use the same reference rules as means refs. Show direct outgoing and incoming links, follow a selected link and return to the previous document. Keep unresolved links visible.

## Outcome

Press l or click Links to search incoming and outgoing references. Enter or click opens a linked preview outside the current filters. Esc returns one step. Unresolved links remain visible. Refresh updates the preview and picker.

Verified with keyboard, mouse, refresh and stale result tests, mise test, go vet and race tests. In a terminal, followed the backlink from wmayv to 1repy and returned to the original search.

Regression tests cover both preview scroll positions when a target or source disappears, with and without a view. Opening Links during view evaluation now waits for the new selection. The full suite, go vet and race tests passed.
