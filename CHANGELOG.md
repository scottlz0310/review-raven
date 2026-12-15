# Changelog

[日本語](CHANGELOG.ja.md)

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed

- Return error envelopes in both structured JSON and text content for comment reading, PR context, PR description, and follow-up tools with `go-sdk` v1.9.0.

### Removed

- Removed the disabled `.github/workflows/codeql.yml` workflow after migrating CodeQL to default setup (#191).

### Changed

- Workflow lint and JSON / YAML syntax checks now use the shared checks from `scottlz0310/.github` v2.0.0, both in the pre-commit hook (requires Docker) and in CI, replacing `reviewdog/action-actionlint`.
- `renovate.json` の `extends` から、中央プリセットで解除済みの非推奨プリセット（`options/automerge`・`options/schedule`・`options/security`）への参照を削除した。スケジュール・待機期間・自動マージ等は中央側で既に解除されているため更新の挙動は変わらず、Dependency Dashboard の警告表示が消える。
- Codecov uploads in CI now authenticate with OIDC (`use_oidc: true`) instead of `CODECOV_TOKEN`.

## [0.12.0] - 2026-11-03

### Documentation

- 横断の責務・関連Issue・進捗観測の文書をreviewers-forestの正本へ統合し、repo側は参照入口と製品固有API契約を維持する。

### Added

- 専用Appに元指摘・HEAD・snapshotを照合する汎用返信とfollow-up Issue作成/検証APIを追加。Issue機能は既定無効のopt-inとし、全件投稿者ゲート・App identity・投稿後読戻し・結果不明時停止を適用する。

- 専用App向けget_pr_contextを追加。本文なしで全コメントの投稿者を既存readerで検証し、PR参照と現在base branchのCI宣言を照合する。skill移行・公開/配備・GitHub MCP整理は後続。

## [0.11.0] - 2026-11-02

### Fixed

- 投稿者検証済みreaderの許可リストを、PR比較元SHAではなく現在のbase branch先頭から取得する。契約v2でbaseRefName/policyBaseShaを必須化し、参照消失は停止、ページング・本文取得中の変更は最大3試行で再検証する。両readerとskillの対応版での移行が必要。

## [0.10.0] - 2026-11-01

### Fixed

- PR本文更新の編集者照合で、GraphQLのBot loginがRESTの末尾[bot]を省略する実表記に対応した。同一Node ID・Bot種別の照合は維持する。

### Added

- 専用AppモードにPR本文の取得・更新APIを追加した。OPEN・期待HEAD・未加工本文hashを照合し、本文のみ1回更新して読戻しのApp編集者をNode IDで確認する。結果不明・不一致は変更済みの可能性を返し、自動再試行しない。

## [0.9.0] - 2026-11-01

### Removed

- 廃案となった認証付き内部連携の依頼台帳・公開受付/resource・内部API・thread-owl配送workerと専用契約/設定を撤去した。App認証・投稿者検証済みreader・定型投稿と既存gatewayモードは維持する。

### Documentation

- PR説明本文を専用AppのMCP経由で更新するB3設計案を追加した。作成者と編集者を区別し、更新前照合・更新後確認と原子的な競合防止を保証できない制約を明記した。APIは未実装。

## [0.8.0] - 2026-10-31

### Added

- 専用App用のpost_review_cycle_commentを追加した。再レビュー依頼と対応サマリに用途を限定し、OPEN PR・期待HEAD・サイクル書式を検証して実投稿者を返す。結果不明時は自動再試行しない。skillの移行・配布・実投稿確認は後続。


### Changed

- リリース共通workflowをrelease-automate v3.2.1へ更新し、準備時の比較元に対象版以上の旧系列タグを選ばない修正を取り込んだ。

## [0.7.0] - 2026-10-31

### Added

- Added `go mod tidy -diff` check to the CI workflow (`lint-test.yml`) and local `pre-commit` hook (`lefthook.yml`) to ensure `go.mod` stays in sync with source code imports and prevent unused direct dependencies.

- 専用 GitHub App モードに `post_runner_escalation` を追加した。会話への通知が無応答のとき、OPEN PR と固定 HEAD を確認して定型コメントを投稿する。投稿失敗時の自動再試行は行わない。

- 安定版の prepare・draft・イメージ生成/再取得検証・finalize を release-automate へ統一した。2言語 CHANGELOG を同時に確定し、日本語本文へ Docker・検証証跡を追記する。開発版の main イメージ配布は維持し、タグ起点の旧公開は廃止する。

- Added a design proposal that revises the review state sharing and progress observation (#144): keep PR + GitHub App identity + the trusted-author allowlist as the shared state, observe progress by subscribing to Squirrel Notifier's local `review-status.json` with `resource-bridge-cli` (option C), and freeze the service-authenticated internal link (no new GitHub users). Documentation only: `docs/design/review-progress-local-status.md`. Nothing is implemented, released or removed.
- Added the `read_pr_comments` tool (#144 B1, #148 step 2 of 2), published in the dedicated GitHub App mode only (the legacy `gateway` surface does not change): it reads a pull request's review thread comments, review bodies and issue comments and enforces "metadata of every page, author check, then text" itself (`internal/reader` over a GitHub source). Bodies are selected with `@include(if: $withBody)`, so the metadata pass never asks GitHub for a body; the server allowlist and the project file at the PR's base ref are both applied; a comment by an author who is not allowed or not known stops it without reading any text, and text that changed between the check and the read is not returned (`SNAPSHOT_CHANGED`). Failures are the contract error envelope without comment text. It also reads every comment of a review thread, where the existing `get_review_threads` with bodies stops at 10 (that tool is unchanged and still lets the caller skip the check; the skill migration to the new tool is Mcp-Docker's). Added `internal/reader/readertest` so the reader, the tool and thread-owl run the same shared scenarios.
- Added the reviewed-side reader contract v1 and its pure logic (#144 B1, #148 step 1 of 2): `docs/design/contracts/reader/` (JSON Schemas for the success and error responses and 20 shared scenarios that review-raven and thread-owl each run against their own implementation) and `internal/reader`, which reads a pull request's review threads, review bodies and issue comments in the order "metadata of every page, author check, then text". No text is requested until every comment's author is in the allowlist (the server allowlist plus the project file at the base ref; a null author, an empty server allowlist and a malformed project file each stop it with their own code), and a text read is returned only if the comments are exactly the ones that were checked (same set, authors and edit timestamps, same head and base): otherwise it is re-read up to 3 times and then reported as `SNAPSHOT_CHANGED` without text. A failure never carries comment text, and its message stays within the contract's 500 characters (a rejected project-file value is quoted only as a 64-character excerpt). `trustedauthors.ParseProjectFile` validates the project allowlist file. The MCP tool, the GitHub source and the skill migration follow in the next change; nothing is exposed yet.
- Added `REVIEW_RAVEN_OWL_INTERNAL_ALLOW_PLAIN_HTTP` (default `false`): an explicit opt-in that lets `REVIEW_RAVEN_OWL_INTERNAL_URL` use plain http on a non-loopback host, for a private container network where the gateway is reached by its service name. The default stays https or loopback; the opt-in relaxes only that rule (credentials, a query or a fragment in the URL and other schemes are still refused), and a value other than `true`/`false` stops startup. `owlclient.ValidateEndpoint` takes the opt-in as an argument. Needed to deploy the delivery to thread-owl on the container network (Mcp-Docker#392).
- Added the delivery client to thread-owl and wired the delivery worker into the server (`internal/owlclient`, #144 R1, #147 step 3b-2 of 2): `REVIEW_RAVEN_OWL_INTERNAL_URL` and `REVIEW_RAVEN_OWL_INTERNAL_TOKEN` (set together; they require the review-request ledger) start the worker that sends queued candidates and cancellations by calling thread-owl's internal MCP tools `accept_review_candidate` and `cancel_review_candidate`, polling every `REVIEW_RAVEN_DELIVERY_INTERVAL_SEC` seconds (default 5). The endpoint must be https, or http on a loopback host, and the service credential travels only as a Bearer token and never appears in a log or an error message. Failures are contract errors: a lost connection, a timeout, a 429 or a 5xx is `UNAVAILABLE` and retried; a refused credential (401/403) is a final `PERMISSION_DENIED`, any other 4xx a final `INVALID_ARGUMENT`; an error answered by thread-owl keeps its contract code. An answer without a candidate id, or a cancellation answer that is not an acknowledgement of the same cancel id, is never treated as success; neither is a cancellation answer whose `githubWriteReconciled` is false or missing (it stays `CANCEL_UNCONFIRMED` and is retried with the same cancel id). HTTP redirects are never followed, so the credential cannot be re-sent to another host or downgraded to http. Startup fails on a half-configured, clear-text or ledger-less delivery. The tests run the client against a fake thread-owl that validates every received input against the contract schemas. Issuing and rotating the credential is the deployment's job, and the real thread-owl side (O1) is still to be implemented.
- Added the outbox delivery worker of the review-request ledger (`internal/reviewrequest`, #144 R1, #147 step 3b-1): `DeliverDue` / `RunDelivery` send the queued `accept_review_candidate` and `cancel_review_candidate` messages to the reviewer side through a `Deliverer` interface, and record the answer on the request. Delivery is at-least-once; a lost acknowledgement or a 5xx-like failure is retried with an exponential, jittered, capped backoff up to the configured attempt limit, after which the request is `dispatch: failed` (`UNAVAILABLE`) and never shown as queued. A rejection by the reviewer side (origin, permission, schema conflict, ...) is final and published as the cause. A candidate is not started for a request that was superseded, cancelled or already finished. For cancellations, the acknowledgement confirms it, `CANCEL_RESULT_POSTED` withdraws it, and `CANCEL_UNCONFIRMED` is retried with the same cancel id; an abandoned cancellation stays requested with its cause and is resumed by repeating the same cancel key. A repeated cancel key resumes only a cancellation whose delivery has ended; while a retry series is alive (including during its backoff) the repeat changes nothing, so a cancellation is never delivered by two series at once or beyond the attempt limit. A shutdown in the middle of a delivery is not counted as a failed attempt. The outbox gains an `outcome` column (added to existing databases). The concrete client for thread-owl and the wiring into the server are the next change (3b-2).
- Added the internal (service-to-service) surface of the review-request ledger (#144 R1, #147 step 3a of 3): `ingest_review_candidate`, `publish_review_result` and `publish_review_observation`, served by a separate MCP server on `/internal/mcp` so that they never appear in the agent-facing tool list, behind its own proxy secret (`REVIEW_RAVEN_INTERNAL_PROXY_SECRET`, which must differ from the public one). It is opt-in with `REVIEW_RAVEN_INTERNAL_SURFACE=true`, requires the review-request ledger, and authorizes each call per service principal, operation and repository from a protected list (`REVIEW_RAVEN_SERVICE_ACL`); a service that may observe also lists the producer IDs it may publish as. A name cannot be both a user and a service, and a public user cannot call the internal tools. Startup fails when the surface is enabled without the ledger, the ACL, or a distinct secret. Tool inputs carry the required `schemaVersion`, and errors use the contract envelope. The outbox delivery worker (raven to thread-owl) is still to come, so observations are rejected until a candidate is dispatched.
- Published the review-request ledger (`internal/reviewrequest`, #144 R1, #147 step 2 of 3): `request_review`, `get_review_request`, `cancel_review_request` and the `review-raven://requests/{cycleId}` resource (read and subscribe). It is opt-in with `REVIEW_RAVEN_REVIEW_REQUESTS=true` and a protected user-to-repository access list `REVIEW_RAVEN_REQUEST_ACL`, and it is honoured only in the dedicated GitHub App mode, where the caller identity is proxy-verified; startup fails without the App mode or with an empty or malformed list, and the existing tool surface does not change when it is off. Neither a known cycle ID nor the App's broad installation permission grants access, and a pull request outside the installation is reported as `PERMISSION_DENIED` so that its existence is not revealed. Tool failures are returned as the contract error envelope in the structured content. Unknown, expired, forbidden and malformed resource URIs are all "not found", and subscriptions use the same authorization as reads. Resource subscribers are notified after each committed change. The ledger now numbers rounds from a per-PR counter that outlives purged requests, keeps idempotency keys and source bindings for their own retention, and keeps a cancellation record from its own clock. Every tool input carries the required contract version `schemaVersion: 1`. Delivery to the reviewer side and execution observations (stage 3) are not wired yet, so a request stays `dispatch: pending`.
- Added the review-request ledger core (`internal/reviewrequest`, #144 R1, #147 step 1 of 3): SQLite tables `review_requests` / `request_keys` / `source_bindings` / `request_outbox` / `expired_cycles`, and the state machine for requests (idempotency scoped to principal and PR, merging of an open request for the same PR/HEAD/reason, supersession by a new HEAD), explicit cancellation (request, acknowledgement, withdrawal when a result wins, resumption with the same key), result references (late results of a superseded cycle are kept on the old cycle), execution observations (epoch / sequence ordering, duplicates, producer assignment) and the snapshot projection. Every produced document is validated against the contract JSON Schemas in tests. State changes and their outbox messages are written in one transaction. The ledger is not exposed through MCP yet and the legacy `trigger_log` / `review_watch` tables are untouched; the public tools, the resource and delivery to thread-owl follow in separate changes.
- Added the review-request cycle contract v1 under `docs/design/contracts/` (#144, R1/O1/I1): JSON Schemas for the three public MCP surfaces, the snapshot, the five internal surfaces, the error envelope and the settings; golden `valid` / `invalid` fixtures (each invalid fixture is a valid base plus a one-point patch); and shared multi-call scenarios that cover every error code. `internal/contracts` tests keep them consistent. The contract adds `terminalReason` / `supersededBy` to the snapshot so consumers can tell superseded and cancelled cycles from a completed one. No production behavior changes; the new APIs are still unimplemented. `google/jsonschema-go` (already a transitive dependency, same version) is now a direct dependency for the tests.

### Changed

- Updated `github.com/google/go-github` from `v89` to `v93` (#164).

- Clarified recovery for review cycles that fail without a result: an authorized cancellation must be acknowledged before a new cycle and round can be requested for the same HEAD. Added R1/O1 acceptance criteria for cancellation races, delayed candidates, and delivery failures (#144, PR #146).

- #144: Audited the current contracts across six repositories and added a responsibility design, phased migration plan, and follow-up issue proposals for review requests, progress subscriptions, execution observations, and review execution. Updated both English and Japanese architecture documents. New APIs and deployment changes are not implemented.

## [0.6.0] - 2026-10-09

### Changed

- 専用Appの配備手順を標準Compose・make運用へ同期し、V4実測結果とinstallation権限の対象範囲を記録した。

### Added

- 専用Appモードでは`REVIEW_RAVEN_PROXY_SECRET`でgatewayからの共有Bearerを検証し、任意のidentity・Bearerによる専用App操作を拒否する。

- 専用GitHub Appのinstallation tokenを使う`github-app`認証モードを追加した（Q8・V4）。Appとinstallationの組織所有・全repo・権限を起動時に照合し、tokenを期限前に更新する。専用モードではreviewed用6 toolだけを公開し、Copilot系・診断・watchを非公開とする。既定のgatewayモードは維持する。実機V4検証とgateway Contents縮小は配備後の別段階。

- Added the read-only `get_trusted_comment_authors` tool and the `TRUSTED_COMMENT_AUTHORS` environment variable (comma-separated GitHub logins). The tool publishes the allowlist of PR comment authors whose text may enter an agent's context, so the allowlist lives in deployment configuration instead of being hard-coded in a skill (#134). Logins are normalized like the reviewed skill's `normalize_login` (ASCII-lowercased, one trailing `[bot]` removed) and de-duplicated; a malformed entry (e.g. a wildcard) stops startup. When the variable is unset, the tool returns the `TRUSTED_AUTHORS_NOT_CONFIGURED` error instead of an empty list, so a caller cannot read "nobody is trusted" as "nothing to check" (fail-closed).

## [0.5.0] - 2026-09-16

### Added

- Added the read-only `list_check_runs_for_sha` tool. It takes a full commit SHA instead of a PR number and returns each check run's `head_sha`, `status`, `conclusion`, `app`, and `html_url` across all pages. Review skills can use it to check CI results against a pinned head SHA without `gh api`. Reruns are collapsed to the latest run for each (app ID, name) pair, and the response reports the deduplication strategy and the count before deduplication. `get_pr_review_cycle_status` keeps its existing `ci_ok` behavior. ([Issue #129](https://github.com/scottlz0310/review-raven/issues/129))

## [0.4.0] - 2026-09-10

### Added

- Added a metadata-only projection to `get_review_threads` via `include_bodies: false`. The projection omits review comment bodies at the GraphQL query level while returning comment IDs, author metadata, URLs, thread resolution state, and pagination completion information. ([Issue #124](https://github.com/scottlz0310/review-raven/issues/124))

### Removed

- Removed both language versions of `review-raven-thread-owl-cycle` from this repository, consolidating skill source and installation in Mcp-Docker. Retired the English skill and both language versions of the unused Copilot-only `pr-review-cycle`, and updated the guides to reference Mcp-Docker's canonical source and installation instructions. ([Issue #122](https://github.com/scottlz0310/review-raven/issues/122))

### Fixed

- Corrected five outdated source links in the stale-guard bug report to point to the current `internal/` directory.

## [0.3.0] - 2026-08-26

> **Breaking release.** Clients that still open a session with the `initialize` handshake are refused. Discover the server through `server/discover` on protocol `2026-07-28` instead.

### Changed

- **Breaking: the deprecated `initialize` handshake is now refused.** review-raven serves MCP protocol `2026-07-28` only, so a POST carrying an `initialize` call is answered with HTTP 400 and JSON-RPC `-32022` (`unsupported protocol version`), whose `data` advertises `supported: ["2026-07-28"]` and echoes the version the client asked for. A batched body is rejected as a whole, so that response carries a null `id` — no single request in the batch owns it. Previously go-sdk answered the handshake and negotiated down to the client's legacy revision — a Codex 0.149.1 A/B run (`mcp_2026_07_28` disabled process-locally) showed review-raven staying `ready` on `2025-06-18` where thread-owl already rejected it, leaving review-raven the last server in the review stack that a pre-SEP-2575 client could still reach. go-sdk exposes no server-side switch for this, so the handshake is gated in front of the SDK handler; the gate matches the modern-only rejection the TS SDK serves thread-owl via `legacy: "reject"`. Clients must discover the server through `server/discover`. Part of the [thread-owl#165](https://github.com/scottlz0310/thread-owl/issues/165) cross-repo MCP `2026-07-28` migration. ([Issue #117](https://github.com/scottlz0310/review-raven/issues/117))

## [0.2.0] - 2026-08-25

> **Breaking release.** Three changes require action from operators: the MCP transport is now stateless on protocol `2026-07-28`, the process-wide GitHub token fallback is gone, and the legacy `copilot-review://` scheme and `COPILOT_REVIEW_*` env vars have been removed. See **Changed** and **Removed** below.

### Added

- `diagnose_github_token` MCP tool — reports the current request's token login and OAuth scopes (parsed from GitHub's `X-OAuth-Scopes` response header on `GET /user`), without ever returning the raw token. Added to help diagnose cases where read operations succeed but a write operation (e.g. `reply_and_resolve_review_thread`) fails with `PERMISSION_DENIED` due to insufficient token scope. ([Issue #89](https://github.com/scottlz0310/review-raven/issues/89))

- `spike-request-scoped-reauth.md` / `.ja.md` — spike investigation into frequent `REAUTH_REQUIRED` on request-scoped (non-watch) tool calls such as `get_review_threads`. Root cause: mcp-gateway builtin mode discards the GitHub provider access token at token exchange, so `EnsureFreshAccessTokenForSubject` hands the gateway RS256 JWT to review-raven as the Bearer token and GitHub rejects it with 401 on every call. Fix belongs to mcp-gateway (filed as [mcp-gateway#188](https://github.com/scottlz0310/mcp-gateway/issues/188)); no review-raven code change required. ([Issue #87](https://github.com/scottlz0310/review-raven/issues/87))

- `docs/skills/thread-owl-review-cycle.md` / `.ja.md` — new skill for the thread-owl reviewed-side cycle. Reads review threads via paginated GraphQL, classifies and fixes, replies and resolves, then posts `@thread-owl re-review requested` as the re-review path. The reviewed-side cycle ends there; the next reviewer-side cycle is triggered by thread-owl's webhook. ([Issue #71](https://github.com/scottlz0310/review-raven/issues/71))

### Fixed

- Docker builds now automatically obtain the Go toolchain patch version declared by `go.mod` when the base image has not caught up yet.

- `ClassifyGitHubError` now recognizes GitHub GraphQL's `"Resource not accessible by integration"` message (returned with HTTP 200 when a GitHub App installation token lacks the required repository permission) and classifies it as `PERMISSION_DENIED`, instead of leaking the raw Go error string to MCP tool callers. Found while investigating [Issue #89](https://github.com/scottlz0310/review-raven/issues/89). ([Issue #92](https://github.com/scottlz0310/review-raven/issues/92))

### Changed

- **Breaking: MCP Streamable HTTP transport is now stateless (`StreamableHTTPOptions.Stateless: true`), negotiating protocol `2026-07-28`.** Upgraded `github.com/modelcontextprotocol/go-sdk` v1.6.1 → v1.7.0, which only accepts `2026-07-28` on Streamable HTTP when the server is stateless (stateful servers negotiate down to `2025-11-25`). Removed the `Mcp-Session-Id`-based session/login binding (`sessionLogins` map, `authorizeSession`/`rememberSession`/`forgetSession`, the periodic pruning loop, and the `sessionRecorder`/`sessionRecorderFlusher` response-header interceptors) — with no session, per-request GitHub token authentication is the sole authorization boundary, and the session-hijacking attack surface these defended against no longer exists. Removed `MCP_SESSION_TIMEOUT_MIN` and the `EventStore`-based stream resumption (`2026-07-28` does not support `Last-Event-ID`). GET and DELETE requests now return `405 Method Not Allowed`, per stateless-server semantics. Contract tests pin the adopted protocol end to end: discovery-first negotiation resolving to `2026-07-28`, representative tool and resource requests over the negotiated session, `server/discover` returning no `Mcp-Session-Id`, the `subscriptions/listen` acknowledgement carrying `io.modelcontextprotocol/subscriptionId`, and the 405 responses. Part of the [thread-owl#165](https://github.com/scottlz0310/thread-owl/issues/165) cross-repo MCP `2026-07-28` migration. ([Issue #111](https://github.com/scottlz0310/review-raven/issues/111))

- `pr-review-cycle` and `review-raven-thread-owl-cycle` skill templates now fail closed before reading PR comment bodies. Only comments from `scottlz0310-user`, Copilot, Thread Owl, and Codecov are trusted. The Copilot identity includes the repository's known `copilot`, `github-copilot`, and `copilot-pull-request-reviewer` login families; GitHub App identities accept their GraphQL login without `[bot]` and REST login with `[bot]`. The preflight uses body-less GraphQL queries and metadata-only REST processing (e.g., via `--jq` projection) before any body-returning review tool. Any other or unverifiable author stops automation for human escalation without quoting or acting on the comment body.
- **Renamed `docs/skills/thread-owl-review-cycle.md` / `.ja.md` to `docs/skills/review-raven-thread-owl-cycle.md` / `.ja.md`**, and updated the `name` frontmatter and cross-reference links in `pr-review-cycle.md` / `.ja.md` accordingly. The old name (`thread-owl-*`) was easily confused with thread-owl's own reviewer-side skill (`thread-owl-pr-reviewer`); prefixing with `review-raven-` makes the owning repository and reviewed-side role unambiguous. Installed personal skill copies (`~/.claude/skills/`, `~/.gemini/antigravity-cli/skills/`) need to be renamed manually to pick up this change. ([Issue #96](https://github.com/scottlz0310/review-raven/issues/96))
- `docs/skills/thread-owl-review-cycle.md` / `.ja.md` — Added verification of thread-owl's Verdict comment (`## @thread-owl Review Verdict: APPROVED` with `Status: READY_TO_MERGE`) to Phase 7, requiring its `Reviewed HEAD SHA` to match the current PR HEAD SHA before proceeding to the Phase 8 merge gate (replaces the previous ambiguous "SHA approved in the latest review" condition; blocks with `AWAITING_THREAD_OWL_VERDICT` when the comment is missing or mismatched). Also fixed a deadlock in Phase U6: `need_re_review` now triggers a re-review request for any fix commit, including `trivial`-only fixes, since even a trivial fix updates the PR HEAD and would otherwise leave thread-owl's existing Verdict comment permanently stale. ([Issue #94](https://github.com/scottlz0310/review-raven/issues/94))
- `docs/skills/thread-owl-review-cycle.ja.md` / `.md` — Added a PR HEAD sync gate to prevent proceeding with reply, resolve, and re-review request before local fixes are pushed. Added `expected_head` tracking to re-review request comment annotations and summary comments. Added PR HEAD SHA verification gate to Phase 8 merge conditions (blocks merge with `APPROVED_HEAD_MISMATCH` on mismatch). ([Issue #84](https://github.com/scottlz0310/review-raven/issues/84))
- `docs/skills/pr-review-cycle.ja.md` / `.md` — Added the same PR HEAD sync gate and Phase 8 merge gate SHA verification to the Copilot review cycle skill. ([Issue #84](https://github.com/scottlz0310/review-raven/issues/84))
- `docs/skills/thread-owl-review-cycle.md` / `.ja.md` — updated to address all unresolved review comments regardless of the author. Updated to use `review-raven` MCP tools (`get_review_threads`, `reply_and_resolve_review_thread`, etc.) as the primary method, with the `gh` CLI (GraphQL/REST API) as a fallback when MCP tools are unavailable. Documented detailed procedures for fetching, replying to, tracking progress, and re-verifying non-thread comments like review bodies and PR comments (issue comments). Added mechanism to persist and recover processed non-thread comment IDs in annotations (`handled_comments`) to avoid duplicate processing. Added update instructions for installed skill templates. ([Issue #76](https://github.com/scottlz0310/review-raven/issues/76))
- `docs/skills/pr-review-cycle.md` / `.ja.md` — added **Phase 1S** (subscription-based wait using `mcp-resource-subscriber --json`) as an alternative to the MCP polling Phase 1. Updated Overall Flow diagram to reflect the two-path entry. ([Issue #74](https://github.com/scottlz0310/review-raven/issues/74))
- `docs/skills/pr-review-cycle.md` / `.ja.md` — explicitly scoped to **Copilot review only**. Phase 6 `REQUEST_REREVIEW` reverted to `request_copilot_review` + Copilot watch loop (as originally designed). Added scope callout and `## See Also` link to `thread-owl-review-cycle`. ([Issue #71](https://github.com/scottlz0310/review-raven/issues/71))
- `docs/architecture.md` / `.ja.md` — added Re-review request flow section documenting the responsibility boundary between review-raven (posts comment), thread-owl (webhook → queue), and mcp-resource-subscriber (subscription bridge). ([Issue #69](https://github.com/scottlz0310/review-raven/issues/69))

- **Go toolchain requirement raised to 1.27.** `go.mod` now declares `go 1.27.0` and the builder image moved to `golang:1.27-alpine`; building from source requires Go 1.27+ (the README requirement was updated to match). `modernc.org/sqlite` moved to v1.57.0. ([PR #108](https://github.com/scottlz0310/review-raven/pull/108))

### Removed

- Removed the process-wide `GITHUB_PERSONAL_ACCESS_TOKEN` / `REVIEW_RAVEN_DEFAULT_USER` fallback. Every GitHub API path now requires the request-scoped identity and Bearer token injected by mcp-gateway and fails closed when either header is missing or malformed. ([Issue #106](https://github.com/scottlz0310/review-raven/issues/106))

- **Legacy `copilot-review://` URI scheme and `COPILOT_REVIEW_*` env vars removed** ([Issue #66](https://github.com/scottlz0310/review-raven/issues/66)):
  - `SubscribeHandler` now returns `ResourceNotFoundError` for `copilot-review://watch/...` URIs instead of silently succeeding (ghost subscriptions). Re-request any active watches.
  - `parseWatchIDFromURI()` no longer accepts `copilot-review://watch/{id}`; only `review-raven://watch/{id}` is valid.
  - `COPILOT_REVIEW_GATEWAY_INTERNAL_URL` / `COPILOT_REVIEW_GATEWAY_INTERNAL_SECRET` fallback removed from `loadConfig()`. Set `REVIEW_RAVEN_GATEWAY_INTERNAL_URL` / `REVIEW_RAVEN_GATEWAY_INTERNAL_SECRET` directly.

## [0.1.0] - 2026-06-08

First release as **review-raven** — product identity rename and architecture docs.
This version restarts the version sequence from `0.1.0`. The pre-rename lineage (`copilot-review-mcp` v2.5.0 – v3.2.0) is preserved below as legacy history.

### Changed

- **Repository renamed from `copilot-review-mcp` to `review-raven`** ([Issue #63](https://github.com/scottlz0310/review-raven/issues/63)):
  - Go module path updated: `github.com/scottlz0310/copilot-review-mcp` → `github.com/scottlz0310/review-raven`
  - MCP server implementation name updated: `"copilot-review-mcp"` → `"review-raven"`; version restarted at `0.1.0`
  - Resource URI scheme updated: `copilot-review://watch/{id}` → `review-raven://watch/{id}`
  - MCP client configuration key updated: `"copilot-review"` → `"review-raven"` (tool prefix: `mcp__review-raven__*`)
  - Environment variables renamed: `COPILOT_REVIEW_GATEWAY_INTERNAL_URL/SECRET` → `REVIEW_RAVEN_GATEWAY_INTERNAL_URL/SECRET` (old names remain as fallback for backward compatibility)
  - Default SQLite path updated: `/data/copilot-review.db` → `/data/review-raven.db` (overridable via `SQLITE_PATH`)
  - Docker image/container/volume names updated: `copilot-review-mcp` → `review-raven`, `copilot-review-data` → `review-raven-data`
  - `.env.template` updated with canonical `REVIEW_RAVEN_*` variable names and a migration/compatibility section for legacy `COPILOT_REVIEW_*` names
  - Legacy URI scheme `copilot-review://watch/{id}` accepted as a deprecated read/subscribe alias; new URIs use `review-raven://watch/{id}` only

### Added

- `docs/architecture.md` / `docs/architecture.ja.md` — new document defining the reviewed-side MCP server role and responsibility boundaries with Thread Owl, mcp-resource-subscriber, and github-mcp-server. Includes Migration / Compatibility section covering URI scheme, environment variable, and tool name compatibility.

---

## Pre-rename history (copilot-review-mcp)

The entries below document the `copilot-review-mcp` era (git tags `v2.5.0` – `v3.2.0`).
Version numbers in this section refer to that lineage and are unrelated to the `review-raven` versioning above.

### [3.2.0] - 2026-05-18

#### Added

- **Phase B delegated background access — gateway integration tests (PR-C)** for [Issue #40](https://github.com/scottlz0310/review-raven/issues/40) (part of [Issue #29](https://github.com/scottlz0310/review-raven/issues/29)):
  - `internal/watch/gateway_integration_test.go` exercises the full chain `gatewayTokenSource → oauth2.ReuseTokenSource → oauth2.Transport → *ghclient.Client → watch.Manager.pollOnce` end-to-end using a fake `POST /internal/v1/whoami` server and a minimal fake GitHub REST surface, mirroring the production wiring in `cmd/server/main.go`'s `buildGatewayClientFactory`.
  - Covers six scenarios: happy path (200 → `COMPLETED`), subject gone (404 → `FAILED`/`AUTH_EXPIRED` with re-seed hint), rotation failed (502/rotation_failed → `FAILED`/`AUTH_EXPIRED` with refresh-rejected hint), single upstream failure stays `WATCHING`, consecutive upstream failures escalate to `FAILED`/`AUTH_EXPIRED` with the consecutive-polls hint, and token rotation visible to GitHub (`oauth2.ReuseTokenSource` re-fetches a rotated token across polls).
  - Distinct from existing `manager_test.go` cases that feed sentinel errors directly through `fakeFetcher`; these tests fail closed if the real gateway-backed wiring regresses (e.g., factory refactor breaks the chain).
- **Phase B delegated background access — client core (PR-A)** for [Issue #29](https://github.com/scottlz0310/review-raven/issues/29):
  - `internal/github/gateway_token_source.go` — `gatewayTokenSource` implements `oauth2.TokenSource` against the gateway's `POST /internal/v1/whoami` endpoint. Validates loopback host (`127.0.0.1` / `::1` / `localhost`) at construction; parses `expires_at` into `oauth2.Token.Expiry` so `oauth2.ReuseTokenSource` only re-resolves near expiry.
  - Sentinel errors `ErrGatewaySubjectGone` (404), `ErrGatewayUnauthorized` (401), `ErrGatewayLoopbackRequired` (403), `ErrGatewayUpstreamFailure` (502), `ErrGatewayBadRequest` (other 4xx), `ErrGatewayNonLoopback`. Mapping to `FailureReasonAuthExpired` / recovery hints is deferred to PR-B.
  - `internal/github/client.go` — new `NewClientWithTokenSource(ctx, ts, threshold)` for dynamic-token clients (no `invalidatingTransport`; activation deferred to PR-B).
  - `internal/tools/server.go` — new `BuilderOptions{GatewayClientFactory}` and `BuildStreamableHandlerWithOptions`. Existing `BuildStreamableHandler(db, threshold)` is unchanged.
  - `cmd/server/main.go` — opt-in via `REVIEW_RAVEN_GATEWAY_INTERNAL_URL` and `REVIEW_RAVEN_GATEWAY_INTERNAL_SECRET`. When unset, watch goroutines keep using `oauth2.StaticTokenSource` (no behavior change). Fail-closed: setting only one of the two env vars exits at startup.
  - **Subject** sent to the gateway is the authenticated GitHub login (per gateway docs).
  - **Limitation**: PoC requires client and gateway on the same host (loopback). Cross-container Docker Compose deployments are not supported in PR-A.

#### Changed

- `watch.Options.ClientFactory` signature extended from `func(ctx, token string) ReviewDataFetcher` to `func(ctx, token, login string) ReviewDataFetcher`. Internal-only callers updated.
- **Phase B PR-A review feedback (PR #30 Copilot review)**:
  - `gatewayTokenSource.Token()` now derives its request context from a configurable parent (`GatewayTokenSourceConfig.Context`) and a single `defaultGatewayTimeout` constant (10s). Cancelling the watch / shutting down the server now propagates into in-flight whoami calls.
  - Non-200 responses now drain a bounded portion of the body before returning the mapped sentinel error, letting `net/http` reuse the underlying keep-alive connection.
  - New `ghclient.ValidateGatewayEndpoint(url, secret)` and `loadConfig` startup check: malformed URL, non-http(s) scheme, non-loopback host, or empty secret now fail-fast at startup instead of silently degrading every watch to static tokens.
  - `buildGatewayClientFactory` now constructs a single shared `*http.Client` once and passes it via `GatewayTokenSourceConfig.HTTPClient` to every per-watch token source (transport / idle-connection pool reuse). Runtime fallback to static tokens (only reachable on empty GitHub login) is now logged at `slog.Error`.
  - `GatewayTokenSourceConfig.HTTPClient` documentation clarified: the token source itself must be per-subject, but the underlying `*http.Client` / `http.Transport` is designed for concurrent reuse and should be shared across watches.

### [3.1.0] - 2026-05-09

#### Added

- **Five new structured error types** in `internal/autherr` completing [Issue #21](https://github.com/scottlz0310/review-raven/issues/21):
  - `PERMISSION_DENIED` — HTTP 403 responses (non-rate-limit)
  - `RATE_LIMITED` — primary (`*github.RateLimitError`) and secondary/abuse (`*github.AbuseRateLimitError`) rate limits; `retryable` and `safe_to_continue` are situation-dependent
  - `NOT_FOUND` — HTTP 404 responses
  - `VALIDATION_ERROR` — HTTP 400 / 422 responses
  - `TRANSIENT_UPSTREAM_ERROR` — HTTP 5xx responses (retryable)
- **`ClassifyGitHubError(err error) *autherr.AuthError`** in `internal/github/client.go` — a single entry point that classifies any GitHub API error (REST `*github.ErrorResponse`, `*github.RateLimitError`, `*github.AbuseRateLimitError`, shurcooL/githubv4 string-matched errors, and already-classified `*autherr.AuthError`) into the appropriate structured error type.
- `tryAuthResult` and `authErrString` in `internal/tools/auth_result.go` now call `ClassifyGitHubError` instead of `IsAuthError`, so all tool handlers automatically return structured errors for any of the 8 error types without additional per-handler changes.

#### Changed

- Skill templates (`docs/skills/`) updated to use MCP server key `copilot-review` (was `review-raven`) and `github` (was `github-mcp-server-docker`), matching the defaults used in mcp-docker / mcp-gateway setups (#23). Usage docs (`docs/usage.md`, `docs/usage.ja.md`) aligned to the same convention.

### [3.0.0] - 2026-05-06

#### Removed

- **Standalone GitHub OAuth App flow removed entirely.** `internal/auth` package (handler, session, token cache) deleted.
- `AuthModeStandalone`, `AuthModeGateway` constants and `AuthMode` type removed from `internal/middleware`.
- `TokenInvalidator` interface and the `inv TokenInvalidator` parameter removed from `BuildStreamableHandler`.
- Environment variables removed: `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET`, `BASE_URL`, `GITHUB_OAUTH_SCOPES`, `SESSION_TTL_MIN`, `TOKEN_CACHE_TTL_MIN`, `TOKEN_EXPIRES_IN_SEC`, `AUTH_MODE`.
- OAuth endpoints (`/.well-known/oauth-authorization-server`, `/authorize`, `/callback`, `/token`, `/register`) now return **410 Gone** with a migration message.

#### Changed

- **mcp-gateway is now required** for authentication. The server trusts the `X-Authenticated-User` header and `Authorization: Bearer` token injected by the gateway.
- `BuildStreamableHandler(db, threshold)` — third argument removed.
- `middleware.Auth()` — no longer accepts a `TokenValidator` or `AuthMode`; gateway-only.
- Version bumped to `3.0.0` in the MCP server implementation metadata.

#### Added

- `BIND_ADDR` environment variable (default `127.0.0.1`). Set to `0.0.0.0` in Docker so the container is reachable from mcp-gateway on the same network.

#### Migration

If you were running with `AUTH_MODE=standalone` or `AUTH_MODE=gateway`:

1. Deploy [mcp-gateway](https://github.com/mcp-b/mcp-gateway) in front of this server.
2. Remove the following environment variables: `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET`, `BASE_URL`, `AUTH_MODE`, `GITHUB_OAUTH_SCOPES`, `SESSION_TTL_MIN`, `TOKEN_CACHE_TTL_MIN`, `TOKEN_EXPIRES_IN_SEC` (see "Breaking Changes" above for the full list of removed variables).
3. Point your MCP client at the mcp-gateway URL. For stdio clients use [mcp-remote](https://github.com/geelen/mcp-remote).

### [2.5.0] - 2026-04-26

#### Added

- Split `services/review-raven/` from [scottlz0310/Mcp-Docker](https://github.com/scottlz0310/Mcp-Docker) into a standalone repository
- Added the OAuth-enabled Streamable HTTP MCP server for Copilot review workflows
- Added async watch tools, review-thread reply/resolve tools, and the `pr-review-cycle` skill template
- Added SQLite-persisted watch state with stale-watch detection after process restart
- Added bilingual English/Japanese README, changelog, watch-tool docs, skill docs, and usage docs
- Added CI to test, scan, build, and publish Docker images to ghcr.io

#### Notes

- This standalone repository preserves release continuity from the original `review-raven` service work in Mcp-Docker; git history was not migrated.
- See `docs/` for related design context and migration history.

[Unreleased]: https://github.com/scottlz0310/review-raven/compare/v0.12.0...HEAD
[0.12.0]: https://github.com/scottlz0310/review-raven/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/scottlz0310/review-raven/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/scottlz0310/review-raven/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/scottlz0310/review-raven/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/scottlz0310/review-raven/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/scottlz0310/review-raven/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/scottlz0310/review-raven/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/scottlz0310/review-raven/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/scottlz0310/review-raven/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/scottlz0310/review-raven/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/scottlz0310/review-raven/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/scottlz0310/review-raven/releases/tag/v0.1.0
