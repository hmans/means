---
created_at: "2026-12-16T08:26:55Z"
data:
  priority: normal
  status: done
  tags:
    - 0.8.0
  type: feature
id: 95tkc
title: Show view columns and explicit columns in CLI tables
updated_at: "2026-12-16T09:20:26Z"
---
Use configured view columns in list and search tables. Allow --columns to override them with data paths and @ document fields. Keep the existing default table and JSON contract.

## Outcome

List and search tables use the selected view columns. Repeat --columns or separate fields with commas to override them. Explicit paths support nested data. JSON and MCP retain all metadata. Semantic tables keep SCORE.

Verified with mise test, go vet, race tests and CLI examples against the issues collection.

Review follow-up: CLI tables prepend the document ID when a view omits it. Explicit --columns accepts spaces around commas and can omit the ID. Regression tests cover both commands and preserve configured ID positions.
