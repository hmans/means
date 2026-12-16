---
created_at: "2026-12-16T09:07:26Z"
data:
  priority: normal
  related:
    - agxw9
    - wmayv
  status: todo
  type: bug
id: ze430
title: Ignore references from failing anyOf branches
updated_at: "2026-12-16T09:07:26Z"
---
A failed schema branch can report a reference even when another branch accepts the value as plain text.

## Reproduction

Use this collection schema.

```yaml
type: object
properties:
  p:
    anyOf:
      - {type: string, minLength: 50, x-means-ref: true}
      - {type: string}
```

Create a document with ID `t` in a fixture and another with `data: {p: t}`. Run `means refs t`. It shows an incoming link at `/p` even though only the unmarked branch matches. Remove the target and run `means doctor` to see a false missing-target diagnostic.

## Acceptance criteria

- Exclude the failed branch from incoming and outgoing links and missing-target diagnostics.
- Keep valid references when a marked branch matches. Report each field only once.
- Cover both cases in regression tests for refs and doctor.
