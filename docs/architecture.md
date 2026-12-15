# Review Platform Architecture

[日本語](architecture.ja.md)

review-raven is the entry point for the side that receives reviews and makes fixes; independent review and the Verdict are handled by thread-owl. Squirrel handles launching, waiting for CI, holding, resuming, notifications, and observing the published status. resource-bridge-cli handles subscribe, read, and tool calls plus structured delivery to the same session; the gateway handles client authentication, identity propagation, and connectivity; Mcp-Docker manages and distributes skills and the environment.

Per the user decision on 2026-11-01, the authenticated internal integration is discontinued, and its dedicated intake, ledger, delivery, and relay are removed. See [responsibilities and scope of removal](design/review-responsibility-boundaries.md) and [related Issues](design/review-responsibility-followups.md).

## Current operation that is maintained

- App mode: uses each GitHub App's identity. The comment reader verifies authors and exposes thread retrieval, reply, resolve, SHA-pinned check runs, and fixed-format posts. [Authentication](github-app-auth.md), [reader contract](design/contracts/reader/README.md).
- Requests: keep thread-owl's `enqueue_review` and the existing queue. Do not enqueue twice in webhook configurations. Registering in the queue and launching an independent reviewer are separate operations.
- Waiting: with resource-bridge-cli, check the ack / requested URI / PR / final status / HEAD of `review://status`, and separately check unresolved threads and the independent Verdict.
- Progress: observe the Squirrel-published `review-status.json` on the same PC with `watch-review-status`. `finished` / `exitCode` is not a substitute for the Verdict.
- Existing gateway mode: Copilot requests, cycle, wait, watch, and SQLite `trigger_log` / `review_watch` remain as shared features. Do not delete them as part of this removal.

No new user accounts, service tokens, or public webhooks are needed. The PR description update API is a [separate B3 design](design/pr-description-update.md) and is not implemented yet. Removing the GitHub MCP is also out of scope for this work.
