---
created_at: "2026-12-16T19:36:11Z"
data:
  priority: normal
  status: done
  type: feature
id: paxty
title: Share embeddings across local Git worktrees
updated_at: "2026-12-16T19:51:19Z"
---
Reuse vectors by profile and exact embedding input across worktrees. Keep different revisions searchable independently and support existing local caches. Verify with real Git worktrees.

## Outcome

Git worktrees reuse checksummed vectors by profile and input. Run means embed in the original checkout to share existing vectors. Local pruning and forced rebuilds preserve other worktrees.

Verified with mise test, including real linked worktrees, failed force recovery, corrupt vectors and symlink rejection.

Review follow-up: Shared cache access errors now warn and preserve local operation. Verified blocked reads, writes, local checkpoints and recovery without another provider call. mise test, mise test -race and go vet passed.
