---
created_at: "2026-12-15T13:48:16Z"
data:
  priority: normal
  status: done
  type: feature
id: fpf76
title: Set a default sort order for collection views
updated_at: "2026-12-15T13:49:44Z"
---
Apply view sort keys in CLI, MCP and TUI. Explicit sort keys override the view. Validate keys at load time and keep schema enum ordering.

## Outcome

Views accept sort arrays. CLI and MCP can override them. The TUI applies the same schema-aware ordering on reload. Verified with mise test and the Open work view.
