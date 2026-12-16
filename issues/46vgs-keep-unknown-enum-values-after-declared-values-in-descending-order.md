---
created_at: "2026-12-16T07:25:26Z"
data:
  priority: normal
  status: done
  type: bug
id: 46vgs
title: Keep unknown enum values after declared values in descending order
updated_at: "2026-12-16T07:26:11Z"
---
Follow-up to gs8qf. Keep declared values first in either direction, sort unknown values among themselves and leave missing or null values last.

## Outcome

Declared enum values precede unknown values in either direction. Unknown values follow the requested direction within their group. Null and missing values stay last. Regression tests reproduced both string and nested numeric failures before the fix. Verified with mise test and go vet ./... afterwards.
