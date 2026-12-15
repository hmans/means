---
created_at: "2026-12-15T14:01:24Z"
data:
  priority: normal
  status: done
  type: feature
id: 6qrwq
title: Align CLI sort keys with filter field names
updated_at: "2026-12-15T14:03:00Z"
---
Use unprefixed data keys and @ for document fields in list and search --sort. Keep v0.6 data filters and the existing view expression language. Cover ambiguous names and invalid keys in tests.

## Outcome

CLI --sort uses bare data keys and @id, @title, @created_at or @updated_at. View and MCP sort paths and Expr syntax are unchanged. Verified with mise test and go vet, including timestamp collisions and repeated datetime filters.
