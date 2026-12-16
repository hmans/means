---
type: feature
---

Sorting by a field whose schema declares an `enum` now follows the enum order instead of alphabetical order. For example, with `enum: [low, normal, high, urgent]`, `--sort -priority` lists urgent items first. In both directions, unknown values follow the declared values. Missing and null values come last.
