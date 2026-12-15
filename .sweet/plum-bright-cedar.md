---
type: feature
---

List and search can now sort results by metadata. Use data keys directly and prefix document fields with `@`, as in `means list --sort status,-@updated_at`. A leading `-` sorts descending. The equivalent MCP sort array is `["data.status","-updated_at"]`. Sorting applies before offset and limit, places missing values last, and keeps results deterministic. In full-text and semantic search, a sort replaces relevance order.
