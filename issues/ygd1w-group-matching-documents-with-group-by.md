---
created_at: "2026-12-16T08:26:55Z"
data:
  priority: normal
  related:
    - sjfa7
  status: done
  tags:
    - 0.8.0
  type: feature
id: ygd1w
title: Group matching documents with --group-by
updated_at: "2026-12-16T09:44:15Z"
---
Show counts per field value for list and search. Define ordering, missing values and non-scalar values. Reuse the same matching rules as count.

## Outcome

CLI list and search --group-by, MCP group_by and Collection.GroupBy return counts by one field across all matches before pagination. Groups follow ascending field order including schema enums. Missing and null share the last group. Arrays and objects count as whole values. JSON includes count, groups and diagnostics.

Verified with mise test, go vet, race tests and CLI checks against the issues collection. Tests include nested data, numeric enum values, multiple index pages and semantic thresholds.
