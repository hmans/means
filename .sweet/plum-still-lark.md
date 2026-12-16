---
type: fix
---

`refs`, the TUI and `doctor` now use all matching `anyOf` branches and the single matching `oneOf` branch. For conditional schemas, only the selected `then` or `else` branch contributes links. Markers in the `if` condition no longer create links. Each field appears once.
