---
created_at: "2026-12-15T13:49:44Z"
data:
  priority: normal
  status: done
  type: bug
id: a3qzr
title: Remove the Homebrew postflight deprecation warning
updated_at: "2026-12-15T13:52:34Z"
---
GitHub issue #52. Generate postflight_steps and verify the macOS quarantine removal step in a release snapshot.

## Outcome

GoReleaser 2.20.2 generates postflight_steps with a macOS-only xattr step. Verified configuration, six snapshot archives, checksums and Homebrew parsing without a deprecation warning.
