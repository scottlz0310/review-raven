# review-raven

For preparing and publishing a stable release, see the [release procedure](docs/release-automation.md).

<p align="center">
  <img src="assets/review_raven_avatar.png" alt="review-raven" width="150">
</p>

[日本語](README.ja.md)

An MCP (Model Context Protocol) server for the **reviewed side** of a PR review workflow. Reads, replies to, and resolves review threads regardless of review provider (Copilot, human reviewer, or bot). Re-review requests are routed through the configured acquisition provider. Built on an **async watch + notification** model designed for LLM agents.

> **mcp-gateway required**: This server must be deployed behind **[mcp-gateway](https://github.com/mcp-b/mcp-gateway)**, which handles authentication and injects `X-Authenticated-User` + `Authorization` headers. Standalone OAuth is not supported. Migrating from `copilot-review-mcp`? See [docs/architecture.md — Migration / Compatibility](docs/architecture.md#migration--compatibility).

## Features

- **Async watch + notification** based. Start a background watch with `start_copilot_review_watch`, then track progress via the cheap `get_copilot_review_watch_status` read and `notifications/resources/updated` events.
- **GraphQL-based Copilot review request**. Avoids the issue where REST `requested_reviewers` silently ignores bot actors.
- **Per-thread review operations**. Reply, resolve, or reply+resolve individual threads using `PRRT_xxx` node IDs.
- **mcp-gateway integration** for authentication. The gateway handles OAuth and injects verified identity headers.
- **Stateless Streamable HTTP** (MCP protocol `2026-07-28` only). `Mcp-Session-Id` is neither issued nor referenced, and per-request user authentication is delegated to mcp-gateway. The GitHub API uses either the user's token or the dedicated App token depending on configuration. The deprecated `initialize` handshake is rejected with JSON-RPC `-32022` (`Unsupported protocol version`), so an old client never negotiates down to a lower version (clients discover via `server/discover`)
- **SQLite-persisted watch state**. Active watches that survive a process restart are observable as `STALE`.

## Tools

In dedicated App mode (`REVIEW_RAVEN_AUTH_MODE=github-app`), the server exposes fetching, replying to, and resolving review items, check runs, author verification, and the runner's fixed-format escalation. Posts are made as `review-raven[bot]`, and the Copilot tools, user-token diagnostics, and watch tools are not exposed. The default `gateway` mode keeps the existing behavior. See [setup, migration, and V4 verification](docs/github-app-auth.md).

For the purpose-specific APIs for generic comment replies and follow-up Issues, and their permission opt-in, see the [contract](docs/follow-up-comments.md).

| Tool | Description |
|---|---|
| `request_copilot_review` | Request a Copilot review on a PR |
| `get_copilot_review_status` | Fetch an instant snapshot from GitHub |
| `start_copilot_review_watch` | Start a background watch (recommended entry point) |
| `get_copilot_review_watch_status` | Cheap read of the current watch state |
| `list_copilot_review_watches` | List your active/recent watches |
| `cancel_copilot_review_watch` | Stop a watch |
| `get_pr_review_cycle_status` | Overall review cycle status and next-action recommendation |
| `get_review_threads` | List review threads (raw data; classification is left to the calling LLM) |
| `reply_to_review_thread` | Post a reply to a thread |
| `resolve_review_thread` | Mark a thread as resolved |
| `reply_and_resolve_review_thread` | Reply then resolve in sequence |
| `list_check_runs_for_sha` | List check runs for a pinned commit SHA (raw data; pass/fail judgement is left to the caller) |
| `wait_for_copilot_review` | Legacy blocking wait (fallback) |
| `diagnose_github_token` | Report the current token's login and OAuth scopes (from the `X-OAuth-Scopes` response header) for diagnosing `PERMISSION_DENIED` failures |
| `get_trusted_comment_authors` | Return the allowlist of PR comment authors whose text may enter an agent's context (the server's `TRUSTED_COMMENT_AUTHORS`). Read-only; fails with `TRUSTED_AUTHORS_NOT_CONFIGURED` when unset |
| `post_review_cycle_comment` | Post a re-review request or response summary with the dedicated App, pinned to the OPEN PR's expected HEAD. Returns the actual author and does not retry automatically on unknown results. [Contract](docs/review-cycle-comment.md) |
| `get_pr_context` | Dedicated App mode only. Fetch the PR reference without bodies, author-verified metadata for all comments, and the current base branch's CI declaration. [Contract](docs/pr-context.md) |
| `get_pr_description` | Dedicated App mode only. Fetch the raw PR body, its SHA-256, HEAD, author, and editor. [Contract](docs/design/pr-description-update.md) |
| `update_pr_description` | Dedicated App mode only. Match the OPEN state, expected HEAD, and body hash, update only the body once, and verify the App editor by read-back. An empty body is allowed. Avoid concurrent edits, and confirm with the user before retrying after an unknown result |
| `post_runner_escalation` | Dedicated App mode only. When a notification to the conversation goes unanswered, check the OPEN PR and the pinned HEAD and post a fixed-format request for action. Does not retry automatically on communication failure |
| `read_pr_comments` | _Dedicated App mode only._ Return the text of a PR's review thread comments, review bodies and issue comments after the tool itself has checked every comment's author (metadata of every page, then the allowlist, then the text). One comment by an author who is not allowed, or whose author is unknown, stops it without reading any text (`UNTRUSTED_COMMENT` / `AUTHOR_CHECK_FAILED`); text that changed between the check and the read is never returned (`SNAPSHOT_CHANGED`). The success carries a `snapshotId` to compare on a later read. Contract: [docs/design/contracts/reader](docs/design/contracts/reader/README.md) |

Reader contract v2 separates `baseSha` (the PR's comparison base) from `baseRefName` / `policyBaseSha` (the declaration source on the current base branch). If the declaration source cannot be confirmed, it stops with `POLICY_REF_UNAVAILABLE`, and a reference that moves during retrieval is re-verified. There is no fallback to the old schema; thread-owl and both skills are aligned to the supporting versions before release and deployment.

`get_review_threads` accepts the optional `include_bodies` input. It defaults to `true` for compatibility; set it to `false` to receive a metadata-only projection that does not select review comment bodies from GitHub. The response includes comment IDs, author metadata, URLs, thread resolution state, and pagination completion information.

`list_check_runs_for_sha` takes `owner`, `repo`, and `sha`, which must be a full 40-character lowercase hex commit SHA. It rejects PR numbers and branch names so the target cannot move between calls. It reads every page and returns each run's `head_sha`, `status`, `conclusion`, `app`, and `html_url`, so callers can check that CI results belong to the commit they pinned. Reruns are collapsed to the run with the highest ID for each (app ID, name) pair, and `deduplication` reports this strategy with the count before deduplication. The tool does not decide success or failure.

See [docs/usage.md](docs/usage.md) for setup and operation. Tool-level details are in [docs/watch-tools.md](docs/watch-tools.md); skill location and installation are described in the [skill guide (Japanese)](docs/skills/README.md). For the architecture and responsibility boundaries with Thread Owl and mcp-resource-subscriber, see [docs/architecture.md](docs/architecture.md).

## Quick Start (Docker + mcp-gateway)

This server requires [mcp-gateway](https://github.com/mcp-b/mcp-gateway) to handle authentication.

```bash
# Start review-raven (internal, not exposed directly)
docker run --rm -p 127.0.0.1:8083:8083 \
  -e BIND_ADDR=0.0.0.0 \
  -v review-raven-data:/data \
  ghcr.io/scottlz0310/review-raven:latest
```

Configure mcp-gateway to proxy the internal address of this server as seen **from the gateway** (e.g., `http://review-raven:8083` on a shared Docker network, or `http://host.docker.internal:8083` on Docker Desktop). See [mcp-gateway docs](https://github.com/mcp-b/mcp-gateway).

**For stdio clients** (Claude Desktop, etc.) use [mcp-remote](https://github.com/geelen/mcp-remote):

```json
{
  "mcpServers": {
    "review-raven": {
      "command": "npx",
      "args": ["-y", "mcp-remote", "https://your-gateway-url/mcp"]
    }
  }
}
```

See [docs/usage.md](docs/usage.md) for the full setup guide.

## Environment Variables

| Variable | Required | Default | Description |
|---|---|---|---|
| `MCP_PORT` | | `8083` | Listen port |
| `BIND_ADDR` | | `127.0.0.1` | Bind address. Use `0.0.0.0` in Docker so the container is reachable from mcp-gateway on the same network |
| `LOG_LEVEL` | | `info` | `debug` / `info` / `warn` / `error` |
| `SQLITE_PATH` | | `/data/review-raven.db` | Path to the watch-state database |
| `IN_PROGRESS_THRESHOLD_SEC` | | `30` | Grace period after a review request before treating the review as in-progress (seconds) |
| `TRUSTED_COMMENT_AUTHORS` | | _(unset)_ | Comma-separated GitHub logins whose PR comments may enter an agent's context (`name` or `name[bot]`; case-insensitive). Published by `get_trusted_comment_authors`. An invalid entry (e.g. a wildcard) stops startup. When unset, the tool fails closed with `TRUSTED_AUTHORS_NOT_CONFIGURED` |
| `REVIEW_RAVEN_GATEWAY_INTERNAL_URL` | | _(unset)_ | **Phase B** — Full URL of the mcp-gateway internal whoami endpoint (e.g. `http://127.0.0.1:8080/internal/v1/whoami`). Must be a loopback address. Set together with `REVIEW_RAVEN_GATEWAY_INTERNAL_SECRET` or leave both unset. |
| `REVIEW_RAVEN_GATEWAY_INTERNAL_SECRET` | | _(unset)_ | **Phase B** — Shared bearer secret for the gateway internal API. Must be set together with `REVIEW_RAVEN_GATEWAY_INTERNAL_URL`. |

**Not supported** (removed in pre-rename `copilot-review-mcp` lineage): `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET`, `BASE_URL`, `GITHUB_OAUTH_SCOPES`, `SESSION_TTL_MIN`, `TOKEN_CACHE_TTL_MIN`, `TOKEN_EXPIRES_IN_SEC`, `AUTH_MODE`.

## Local Development

Requires Go 1.27+.

```bash
# Run tests
go test ./...

# Build
go build -o bin/review-raven ./cmd/server

# Build Docker image
docker build -t review-raven:dev .
```

## History

This repository is a split-out of `services/review-raven/` from [scottlz0310/Mcp-Docker](https://github.com/scottlz0310/Mcp-Docker). Git history was not migrated. Related PRs and Issues from Mcp-Docker (`#47`, `#52`, `#53`, `#55`–`#58`, `#62`, `#63`–`#68`, `#74`–`#77`, `#92`, etc.) are referenced in the documents under `docs/`.

## License

MIT License — see [LICENSE](LICENSE).
