---
created_at: "2026-12-16T08:26:55Z"
data:
  priority: normal
  status: done
  tags:
    - 0.8.0
  type: feature
id: sjfa7
title: Count matching documents with --count
updated_at: "2026-12-16T09:26:07Z"
---
Return a count for list and search after filters and before pagination. Cover text and JSON output and preserve diagnostics. Define how agents access the same count.

## Outcome

CLI list and search support --count. Text prints the total on stdout and diagnostics on stderr. JSON and MCP count:true return count and diagnostics. Collection.Count accepts SearchOptions. Counts include all matches after filters and the semantic threshold, before pagination.

Verified with mise test, go vet, race tests and comparisons with unlimited results in the issues collection.
