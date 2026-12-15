---
created_at: "2026-12-15T13:49:44Z"
data:
  priority: normal
  status: done
  type: feature
id: jc7qx
title: Filter by document creation and update timestamps
updated_at: "2026-12-15T13:52:08Z"
---
Support both document timestamps in list and search datetime filters across CLI and MCP. Preserve existing data.created_at and data.updated_at queries.

## Outcome

Use @created_at or @updated_at with datetime filters in CLI and MCP list/search. Plain names still query application data. Verified via mise test, go vet and the Recently updated view.
