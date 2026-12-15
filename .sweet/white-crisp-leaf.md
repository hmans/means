---
type: feature
breaking: true
---

Filter list and search by document timestamps with `--after @updated_at=2026-10-01T00:00:00Z` or the other datetime flags. MCP list and search accept the same fields in `datetime`. Plain `created_at` and `updated_at` still select data fields. Datetime filters now reserve a leading `@` for document timestamps. For data keys starting with `@`, use `where` with bracket notation such as `data["@due"]`.
