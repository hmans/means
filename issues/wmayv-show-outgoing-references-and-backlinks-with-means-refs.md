---
created_at: "2026-12-16T08:26:55Z"
data:
  priority: normal
  related:
    - agxw9
  status: done
  tags:
    - 0.8.0
  type: feature
id: wmayv
title: Show outgoing references and backlinks with means refs
updated_at: "2026-12-16T09:09:02Z"
---
Build on agxw9. Show direct references marked by x-means-ref in both directions. Include field paths, IDs and titles in CLI text, JSON, MCP and Go. Keep missing targets visible. Make it easy to check incoming references before deletion without changing delete behavior.

## Outcome

CLI refs, MCP refs and Collection.Refs report direct incoming and outgoing links with data-relative JSON Pointers, unresolved targets and scan diagnostics. The issues collection uses related links for an example. Verified with mise test, go vet, race tests and an offline scan of ./issues.

Review follow-up: Sort array indices numerically in both directions. Document collection boundaries and how refs and doctor handle ambiguous targets. Regression tests cover 12 links and nested paths. The full suite, vet and race tests passed.
