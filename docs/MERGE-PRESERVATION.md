# Merge Preservation Contract — Doni Arsy Fork Features

> **ACTIVE MERGE CONTRACT — DO NOT DELETE OR REPLACE THIS FILE DURING AN
> UPSTREAM MERGE.** This file is the authority for what must survive a merge
> from `upstream/main`. If a conflict touches this file, keep the fork version
> and append only new information.

## 0. Read this before merging

1. Never accept an upstream deletion of a `FP-*` path or symbol without an
   explicit retirement entry in the **Merge Decision Log** at the end.
2. For fork-owned files, keep the fork version. For shared files, merge by hand
   and preserve the fork block described in the feature card.
3. Run the **One-Command Preservation Audit** before committing the merge.
4. Run `git -C headplane pnpm run check:fork` for submodule features.
5. Record the upstream SHA, merge commit, audit result, and any restores in the
   **Merge Decision Log**.
6. Update `CHANGELOG.md` and `session.md` in the same merge commit.

If any audit check fails, stop. Do not push the merge.

## 1. Feature manifest

Stable IDs are used in conflict notes, commit messages, and the decision log.

| ID | Feature | Author | Status | Critical paths / tokens |
| --- | --- | --- | --- | --- |
| `FP-001` | Fork identity, module path, build metadata | Doni Arsy | Active | `go.mod`, `Dockerfile`, `Makefile`, `APP_VERSION`, `__COMMIT_HASH__` |
| `FP-002` | Update checker | Doni Arsy | Active / DO NOT REMOVE | `hscontrol/updatecheck/`, `hscontrol/api/v1/updatecheck.go`, `HEADSCALE_UPDATE_CHECK_REPO` |
| `FP-003` | DERP status endpoint | Doni Arsy | Active | `hscontrol/api/v1/derp.go`, `GET /api/v1/derp` |
| `FP-004` | Webhooks | Doni Arsy | Active | `hscontrol/api/v1/webhooks.go`, `hscontrol/webhook.go`, `202609301000-create-webhooks-table` |
| `FP-005` | Machine approval API | Doni Arsy | Active | `hscontrol/api/v1/machines.go`, `machine_approve`, `devices:core` |
| `FP-006` | Headplane local admin, settings, admin UI | Doni Arsy (gitlinks) | Active | `headplane`, `hscontrol/db/migrate_headplane.go`, `202610050900-repair-headplane-schema` |
| `FP-007` | OIDC groups in ACLs | Doni Arsy | Active | `OIDCGroups`, `oidc_groups`, `Groups.ContainsOrOIDC` |
| `FP-008` | Phase 10/11 expansion | Doni Arsy | Active | `/routes`, `/instances`, `headplane/app/plugins/`, `docs/automation.md` |
| `FP-009` | QR registration | Doni Arsy | Active | `hscontrol/qr/`, `headscale-registration`, `/machines/scan-qr` |
| `FP-010` | Server info / admin technical info | Denny Lastpaste (adjacent) | Active | `hscontrol/api/v1/serverinfo.go`, `/api/admin/server-info` |
| `FP-011` | Observability and readiness | Doni Arsy | Active | `GET /ready`, `docs/usage/observability.md` |
| `FP-012` | UI/UX and accessibility | Doni Arsy (gitlinks) | Active | `EmptyState`, `LoadingSpinner`, `docs/usage/ui-guide.md` |
| `FP-013` | Documentation and development process | Doni Arsy | Active | `ARCHITECTURE.md`, `CODE_GRAPH.md`, `SPECIFICATION.md`, `ROADMAP.md`, `SCHEMA.md`, this file |
| `FP-014` | Small load-bearing fixes | Doni Arsy | Active | `Credential.Clone`, `testify/assert`, `capver`, `zerolog` |
| `FP-015` | Deliberate removals | Doni Arsy | Negative list | `*.md` ignore, removed agent docs — do **not** restore |
| `FP-016` | Headplane gitlink selection | Doni Arsy | Active | `headplane` gitlink, `pnpm run check:fork` |
| `FP-017` | Legacy fork config key aliases | Denny Lastpaste | Active | `hscontrol/config/keys.go`, `applyLegacyAliases`, `derp.server.auto_update_enabled` |
| `FP-018` | Headplane custom groups and notes | Denny Lastpaste | Active / DO NOT REMOVE | `headplane/app/server/annotations.ts`, `resource_annotations`, `update_metadata`, `resolveMachineAnnotation` |
| `FP-019` | Pending registration approval | Denny Lastpaste | Active / DO NOT REMOVE | `hscontrol/api/v1/auth.go`, `GET /api/v1/auth/pending`, `PendingRegistrations`, `TestAPIV1AuthPendingFullRouter`, `headplane/app/routes/api/registrations.ts`, `pendingRegistrationsResource`, `PendingRegistrations`, `headplane/app/utils/live-data.tsx` |
| `FP-020` | Pending route approval | Denny Lastpaste | Active / DO NOT REMOVE | `hscontrol/api/v1/nodes.go`, `GET /api/v1/node/routes/pending`, `PendingRoutes`, `TestAPIV1NodePendingRoutes`, `headplane/app/routes/api/routes.ts`, `pendingRoutesResource`, `rejected_routes`, `PendingRoutes` |
| `FP-021` | Headplane machine attention, inventory export, diagnostics | Denny Lastpaste | Active / DO NOT REMOVE | `headplane/app/utils/node-info.ts`, `needsUpdate`, `isExpiringSoon`, `AttentionSummary`, `ExportMenu`, `formatMachineDiagnostics` |
| `FP-022` | Headplane policy history, notifications, status page, bulk actions, cleanup | Denny Lastpaste | Active / DO NOT REMOVE | `headplane/app/server/policy-history.ts`, `headplane/app/server/notifications.ts`, `headplane/app/routes/status/page.tsx`, `policy_history`, `notification_state`, `batch_approve`, `buildCleanupReport` |
| `FP-023` | Headscale lifecycle webhooks and v1 node compatibility fields | Denny Lastpaste | Active / DO NOT REMOVE | `hscontrol/types/webhook.go`, `hscontrol/webhook.go`, `hscontrol/state/state.go`, `hscontrol/api/v1/nodes.go`, `node_registered`, `route_pending`, `user_disabled`, `clientVersion`, `problems` |

## 2. Scope and attribution

The scan was performed on 2026-11-22 against all `origin/*` refs. At scan time
`origin/main` was `9ef033c7`; the local working tree was at `3c788b7a`.

- Doni-authored commits reachable from `origin`: **297**
- Non-merge commits: **172**
- Merge commits: **124**

Pure merge commits, Cline checkpoint/index commits, and release/changelog-only
commits are not standalone feature code. They may contain conflict resolutions,
so review them when a feature disappears after a merge.

Attribution is by commit author `Doni Arsy <arsydoni4326@gmail.com>`.
`FP-010` and the `hscontrol/qr_api.go` part of `FP-009` were authored by
**Denny Lastpaste**, not Doni; they are included because they are load-bearing
fork features and easy to lose in an upstream merge.

The `headplane/` submodule contains **zero** Doni-authored commits in this
clone. Doni's parent-repository contribution there is gitlink selection and
integration (`FP-016`). Preserve the intended gitlink and the features it
represents.

Regenerate the raw inventory with:

```bash
git log --remotes=origin --author='Doni Arsy' --no-merges --oneline
git log --remotes=origin --author='Doni Arsy' --merges --oneline
git diff --name-status upstream/main...origin/main
```

## 3. Feature preservation cards

Each card is a self-contained merge instruction. Copy the card ID into conflict
notes and the decision log.

### FP-001 — Fork identity, module path, and build metadata

- **Author:** Doni Arsy
- **Last known good:** `7337a8a9`, `573ac29b`, `a6c6563d`, `9d4a0bba`,
  `5b7f06ce`, `190cdd75`, `dcc7d641`
- **Protected paths:** `go.mod`, Go imports across `cmd/`, `hscontrol/`,
  `integration/`, `gen/`, `Dockerfile`, `Makefile`,
  `.github/workflows/deploy.yaml`, `.goreleaser.yml`, `nix/`, docs, and
  `headplane/vite.config.ts`.
- **Required tokens:** `module github.com/blackhiden/headscale`, `APP_VERSION`,
  `APP_COMMIT`, `BUILD_DATE`, `__COMMIT_HASH__`, `__BUILD_TIME__`.
- **Contract:** Fork version suffix is documented as `-arsydoni4326-alt`.
  Build metadata is injected into `hscontrol/types.{Version,Commit,BuildDate}`.
  Some upstream URLs remain intentionally in user docs; review before blanket
  replacement.
- **Conflict rule:** Keep the fork module path in Go code and configuration.
  Do not accept an upstream reversion to `github.com/juanfont/headscale` in
  imports or build flags.
- **Restore:** `git checkout <last-good> -- go.mod Dockerfile Makefile .github/workflows/deploy.yaml .goreleaser.yml`
- **Verify:** `go build ./cmd/headscale` and
  `git grep -n 'github.com/juanfont/headscale' -- '*.go' '*.yaml' '*.yml'`
  (review remaining hits).

### FP-002 — Update checker

- **Author:** Doni Arsy
- **Last known good:** `99245073`, `af2d315d`, `1df134a8`, `e985a037`,
  `08c26100`, `3ba121c7`
- **Protected paths:** `hscontrol/updatecheck/`,
  `hscontrol/api/v1/updatecheck.go`, `hscontrol/apiv1_updatecheck_test.go`,
  `headplane/app/update-check/`, `headplane/app/routes/util/update-check.ts`.
- **Required tokens:** `DO NOT REMOVE`, `UpdateCheckResult`,
  `HEADSCALE_UPDATE_CHECK_REPO`, `DisableUpdateCheck`,
  `headscale_updatecheck_requests_total`.
- **Contract:** `GET /api/v1/update-check` is unauthenticated. Without
  `?check=true` it returns current version info; with it, fetch remote
  release/commit, compare, and cache for 15 minutes. Metrics must remain
  registered.
- **Conflict rule:** If upstream deletes `hscontrol/updatecheck/`, restore the
  whole directory. If upstream rewrites `updatecheck.go`, keep
  `registerUpdateCheck` with no `Security` requirement and the
  `BuildResponse(check, disabled)` call.
- **Restore:** `git checkout <last-good> -- hscontrol/updatecheck hscontrol/api/v1/updatecheck.go headplane/app/update-check`
- **Verify:** `go test ./hscontrol/updatecheck/...` and
  `go test ./hscontrol -run TestAPIV1UpdateCheck -count=1`.

### FP-003 — DERP status endpoint

- **Author:** Doni Arsy
- **Last known good:** `b0764611`
- **Protected paths:** `hscontrol/api/v1/derp.go`,
  `hscontrol/apiv1_derp_test.go`, `hscontrol/servertest/derp_test.go`,
  `headplane/app/routes/derp/`.
- **Required tokens:** `getDerp`, `/api/v1/derp`, `DERPResponseBody`,
  `totalRegions`.
- **Contract:** Authenticated read-only endpoint returning `configured`,
  `totalRegions`, and sorted `regions` with DERP/STUN ports and IP addresses.
- **Conflict rule:** Never accept deletion of `derp.go`. If upstream adds a
  similar endpoint, merge it but keep this response shape and OpenAPI
  operation ID.
- **Restore:** `git checkout b0764611 -- hscontrol/api/v1/derp.go hscontrol/apiv1_derp_test.go`
- **Verify:** `go test ./hscontrol -run TestAPIV1Derp -count=1`.

### FP-004 — Webhooks

- **Author:** Doni Arsy
- **Last known good:** `d3b29def`, `2421cbdb`
- **Protected paths:** `hscontrol/api/v1/webhooks.go`, `hscontrol/webhook.go`,
  `hscontrol/webhook_test.go`, `hscontrol/types/webhook.go`,
  `hscontrol/db/webhook.go`, `hscontrol/db/migrate_webhooks.go`,
  `hscontrol/db/schema.sql`, `docs/usage/webhooks.md`.
- **Required tokens:** `202609301000-create-webhooks-table`,
  `X-Headscale-Signature`, `node_up`, `alert_firing`,
  `headscale_webhook_dispatch_total`.
- **Contract:** CRUD at `/api/v1/webhooks`; async JSON POST dispatch; optional
  HMAC-SHA256; explicit per-dialect DDL. Do not replace the migration DDL with
  `AutoMigrate`.
- **Conflict rule:** Keep the migration ID and its position in the migration
  array. Never reorder migrations.
- **Restore:** `git checkout <last-good> -- hscontrol/api/v1/webhooks.go hscontrol/webhook.go hscontrol/db/webhook.go hscontrol/db/migrate_webhooks.go hscontrol/db/schema.sql`
- **Verify:** `go test ./hscontrol -run TestWebhook -count=1` and
  `go test ./hscontrol/db -count=1`.

### FP-005 — Machine approval API

- **Author:** Doni Arsy
- **Last known good:** `2421cbdb`
- **Protected paths:** `hscontrol/api/v1/machines.go`,
  `hscontrol/apiv1_machines_test.go`, `gen/client/v1/client.gen.go`,
  `docs/ref/api.md`, `docs/ref/registration.md`.
- **Required tokens:** `approveMachine`, `approveMachines`, `devices:core`,
  `machine_approve_bulk`, `nodeIds`.
- **Contract:** Single and bulk approval endpoints. Approval clears expiry.
  Bulk is non-atomic with per-node results. Admin API key or `devices:core`
  OAuth scope required; read-only tokens get `403`.
- **Conflict rule:** If upstream adds a different approval API, keep both or
  explicitly retire this one in the decision log. Do not drop the generated
  client operations.
- **Restore:** `git checkout 2421cbdb -- hscontrol/api/v1/machines.go hscontrol/apiv1_machines_test.go gen/client/v1/client.gen.go`
- **Verify:** `go test ./hscontrol -run TestAPIV1Machines -count=1`.

### FP-006 — Headplane local admin, settings, and admin UI

- **Author:** Doni Arsy (parent-repo gitlink integration)
- **Last known good:** `8e2131bf`, `0370cd5d`, `04f5d145`, `a64257cc`,
  `e82f2fbd`, `1e3a0b50`, `9fbba83b`, `6975b340`, `a13af9cb`, `01c8474c`,
  `254587a4`, `28222aa6`, `c5076575`, `c09ade7d`
- **Protected paths:** `headplane` gitlink,
  `hscontrol/db/migrate_headplane.go`, `hscontrol/db/schema.sql`,
  `hscontrol/db/db.go`, `docs/usage/authentication.md`,
  `docs/usage/settings.md`, `docs/ref/api/headplane-settings.md`,
  `docs/ref/api/headplane-users.md`.
- **Required tokens:** `202610050900-repair-headplane-schema`,
  `202610050930-normalize-headplane-indexes`, `headplane_users`,
  `headplane_settings`, `localAdminContext`, `createPasswordSession`,
  `check:fork`.
- **Contract:** One local administrator in Headplane config with bcrypt
  password; API-key login is secondary. Password sessions, rate limiting,
  atomic config writes, session invalidation, optional `user.name`/`user.avatar`.
  API-key operations are proxied through the Headplane backend. Legacy tables
  are rollback data only.
- **Conflict rule:** Do **not** restore retired Go files
  `hscontrol/headplane_auth.go`, `hscontrol/headplane_settings.go`, or
  `hscontrol/headplane_users.go`. Preserve the Headplane implementation and the
  schema repair migrations.
- **Restore:** `git checkout <last-good> -- hscontrol/db/migrate_headplane.go hscontrol/db/schema.sql hscontrol/db/db.go` then restore the intended `headplane` gitlink (see `FP-016`).
- **Verify:** `git -C headplane pnpm run check:fork`,
  `git -C headplane pnpm run test:unit`, and
  `go test ./hscontrol/db -count=1`.

### FP-007 — OIDC groups in ACLs

- **Author:** Doni Arsy
- **Last known good:** `08c26100`
- **Protected paths:** `hscontrol/types/users.go`,
  `hscontrol/types/types_view.go`, `hscontrol/types/types_clone.go`,
  `hscontrol/policy/v2/types.go`, `hscontrol/policy/v2/policy.go`,
  `hscontrol/api/v1/types.go`, `hscontrol/api/v2/users.go`,
  `gen/client/v1/client.gen.go`, `gen/client/v2/client.gen.go`,
  `hscontrol/db/schema.sql`, `hscontrol/db/db.go`,
  `hscontrol/policy/v2/oidc_groups_test.go`, `docs/ref/policy.md`,
  `docs/ref/oidc.md`.
- **Required tokens:** `OIDCGroups`, `oidc_groups`,
  `202609291402-add-oidc-groups-to-users`, `Groups.ContainsOrOIDC`,
  `oidcGroups`.
- **Contract:** OIDC `groups` claim is stored on users and refreshed at login.
  Groups resolve in ACLs, grants, `tagOwners`, and `autoApprovers`.
  Policy-defined groups take precedence.
- **Conflict rule:** Keep the migration ID and column. If upstream adds a
  different group model, merge it but keep `oidcGroups` in v1/v2 responses.
- **Restore:** `git checkout 08c26100 -- hscontrol/types/users.go hscontrol/policy/v2/types.go hscontrol/api/v1/types.go hscontrol/api/v2/users.go hscontrol/db/schema.sql`
- **Verify:** `go test ./hscontrol/policy/v2 -run OIDC -count=1` and
  `go test ./hscontrol -run 'TestAPIV1.*User' -count=1`.

### FP-008 — Phase 10/11 feature expansion

- **Author:** Doni Arsy
- **Last known good:** `08c26100`, `3edf7ee8`, `b3dc40c0`, `3f0df94e`,
  `d3b29def`, `8fafea34`
- **Protected paths:** `headplane/app/routes/routes/`,
  `headplane/app/plugins/`, `headplane/app/routes/instances/`,
  `docs/ref/extending.md`, `docs/automation.md`,
  `docs/ref/integration/tools.md`, `docs/usage/observability.md`.
- **Required tokens:** `machine.rotate_key`, `/routes`, `/instances`,
  `INSTANCE_ENCRYPTION_SECRET`, `docs/ref/extending.md`.
- **Contract:** Key rotation, route overview, DNS `extra_records_path` notice,
  CNAME/IP validation, plugin system, multi-instance dashboard with encrypted
  credentials, and automation docs.
- **Conflict rule:** These are mostly submodule features; preserve the gitlink
  and the docs. Do not let upstream docs replace `docs/ref/extending.md` with a
  version that drops fork extension points.
- **Restore:** `git checkout <last-good> -- docs/ref/extending.md docs/automation.md docs/ref/integration/tools.md` and restore the gitlink.
- **Verify:** `git -C headplane pnpm run test:unit` and inspect `/routes` and
  `/instances` routes.

### FP-009 — QR registration

- **Author:** Doni Arsy; adjacent `qr_api.go` by Denny Lastpaste
- **Last known good:** `f5521675`, `b55c6e18`, `3190ef73`, `a3911b1e`,
  `6cfae2e3`, `70fb8f45`, `681d5675`, `22d85755`, `9ca1b306`, `94aac78d`,
  `4cf43205`, `67cb981b`, `77fc2040`, `526f3a4f`, `c5bfb7ba`, `6312bb7f`
- **Protected paths:** `hscontrol/qr/`, `hscontrol/qr_api.go`,
  `hscontrol/handlers.go`, `hscontrol/templates/register_confirm.go`,
  `hscontrol/state/auth_cache_test.go`, `headplane/app/routes/machines/scan-qr.tsx`,
  `headplane/app/components/qr-scanner/`, `docs/api/qr-payload.md`,
  `docs/usage/registration.md`, `docs/ref/registration.md`.
- **Required tokens:** `headscale-registration`, `NewRegistrationPayload`,
  `GenerateRegistrationQR`, `/api/v1/registration/qr/{auth_id}`,
  `/machines/scan-qr`, `html5-qrcode`.
- **Contract:** QR payload contains `type`, `version`, `auth_id`, `server_url`,
  `expires_at`. Expiry is bound to the pending registration cache deadline.
  Headscale remains authoritative for single-use auth IDs. The open JSON API
  returns 200/400/404/410.
- **Conflict rule:** Never let upstream remove `hscontrol/qr/` or the QR section
  of the registration templates. Keep the expiry binding; do not refresh the
  deadline on page reload.
- **Restore:** `git checkout <last-good> -- hscontrol/qr hscontrol/qr_api.go hscontrol/templates/register_confirm.go docs/api/qr-payload.md` and restore the gitlink.
- **Verify:** `go test ./hscontrol/qr -count=1`,
  `go test ./hscontrol/state -run 'Test(AuthCache|SetAuthCacheEntry)' -count=1`,
  `git -C headplane pnpm run test:component`.

### FP-010 — Server info / admin technical info

- **Author:** Denny Lastpaste (adjacent, not Doni)
- **Last known good:** current `origin/main`
- **Protected paths:** `hscontrol/api/v1/serverinfo.go`,
  `headplane/app/routes/api/admin/server-info.ts`,
  `headplane/app/routes/admin/components/technical-info-section.tsx`,
  `docs/api/server-info.md`, `docs/usage/admin-technical-info.md`.
- **Required tokens:** `getServerInfo`, `/api/v1/server-info`,
  `/api/admin/server-info`, `ServerInfoResponseBody`.
- **Contract:** Authenticated, read-only, non-sensitive system info. Headplane
  merges Headscale and Headplane info and degrades gracefully.
- **Conflict rule:** Keep both endpoints and the admin-only access. Do not
  expose secrets or detailed hardware identifiers.
- **Restore:** `git checkout <last-good> -- hscontrol/api/v1/serverinfo.go docs/api/server-info.md docs/usage/admin-technical-info.md` and restore the gitlink.
- **Verify:** `go test ./hscontrol -run TestAPIV1ServerInfo -count=1` and
  `git -C headplane pnpm run test:unit`.

### FP-011 — Observability and readiness

- **Author:** Doni Arsy
- **Last known good:** `bf271929`
- **Protected paths:** `hscontrol/handlers.go`, `hscontrol/app.go`,
  `hscontrol/handlers_test.go`, `docs/usage/observability.md`.
- **Required tokens:** `ReadyHandler`, `/ready`, `TestReadyHandler`,
  `headscale_updatecheck_requests_total`.
- **Contract:** `/ready` returns 200 when the database is reachable and 503
  otherwise. Observability docs catalog endpoints, metrics, logging, debug
  endpoints, alerts, and the Grafana dashboard.
- **Conflict rule:** Do not drop `/ready` or the fork-specific metrics section.
- **Restore:** `git checkout bf271929 -- hscontrol/handlers.go hscontrol/app.go hscontrol/handlers_test.go docs/usage/observability.md`
- **Verify:** `go test ./hscontrol -run 'Test(Health|Ready|Version)Handler' -count=1`.

### FP-012 — UI/UX and accessibility

- **Author:** Doni Arsy (gitlink integration)
- **Last known good:** `250afc5c`, `9929dd07`, `2d3c18af`, `411bebf4`
- **Protected paths:** `headplane/app/components/empty-state.tsx`,
  `headplane/app/components/loading-spinner.tsx`,
  `headplane/app/components/error-banner.tsx`, `docs/usage/ui-guide.md`.
- **Required tokens:** `EmptyState`, `LoadingSpinner`, `ErrorBanner`,
  `test:a11y`.
- **Contract:** Standardized empty/loading/error states, accessibility docs,
  axe-core/e2e coverage, design tokens, responsive navigation, full-width
  admin cards, avatar display, and admin menu fixes.
- **Conflict rule:** Preserve the gitlink and `docs/usage/ui-guide.md`. Do not
  treat screenshot placeholders as missing files.
- **Restore:** `git checkout <last-good> -- docs/usage/ui-guide.md` and restore
  the gitlink.
- **Verify:** `git -C headplane pnpm run test:component` and
  `git -C headplane pnpm run test:a11y`.

### FP-013 — Documentation and development process

- **Author:** Doni Arsy
- **Last known good:** `af2d315d`, `a06d0a9e`, `1df134a8`, `68920d38`,
  `3ba121c7`, `08c26100`, `23a88d24`, `3edf7ee8`
- **Protected paths:** `ARCHITECTURE.md`, `CODE_GRAPH.md`, `SPECIFICATION.md`,
  `ROADMAP.md`, `CHANGELOG.md`, `CONTRIBUTING.md`, `session.md`, `SCHEMA.md`,
  `docs/MERGE-PRESERVATION.md`, `docs/about/fork.md`, `docs/about/testing.md`,
  `docs/troubleshooting.md`, `docs/migration-v0.36.3-to-v1.0.0.md`,
  `docs/parallel-development.md`, `docs/parallel-development-workflow.md`,
  `scripts/parallel-feature-worktrees.sh`, `scripts/phase13c-setup.sh`,
  `.github/workflows/fork-features.yml`.
- **Required tokens:** `Feature Preservation`, `DO NOT REMOVE`, `check:fork`,
  `fork-features.yml`.
- **Contract:** Root and user docs describe fork features. The CI gate checks
  four paths only; this contract is the broader checklist.
- **Conflict rule:** If upstream deletes a required doc, restore it. If upstream
  edits it, merge the upstream text but keep the fork-specific sections.
- **Restore:** `git checkout <last-good> -- ARCHITECTURE.md CODE_GRAPH.md SPECIFICATION.md ROADMAP.md CONTRIBUTING.md SCHEMA.md docs/MERGE-PRESERVATION.md`
- **Verify:** `mkdocs build --strict` (when the Material theme is installed).

### FP-014 — Small but load-bearing fixes

- **Author:** Doni Arsy
- **Last known good:** `ab651692`, `5c9c91eb`, plus lint-fix commits
- **Protected paths:** `hscontrol/types/types_clone.go`,
  `hscontrol/servertest/sshcheck_test.go`, `hscontrol/noise_test.go`,
  `hscontrol/db/db.go`, `hscontrol/webhook_test.go`.
- **Required tokens:** `src.User.Clone()`, `testify/assert`, `capver`,
  `zerolog`, `202610031721-create-headplane-users` must appear **once**.
- **Contract:** `Credential.Clone()` deep-copies `User`; SSH check tests import
  `assert`; noise tests import `capver` and `zerolog`; duplicate migration
  entry removed; webhook test isolated; context-aware HTTP requests in tests.
- **Conflict rule:** These are single-line fixes that upstream conflict
  resolution often drops. Check them explicitly after every merge.
- **Restore:** `git checkout <last-good> -- hscontrol/types/types_clone.go hscontrol/servertest/sshcheck_test.go hscontrol/noise_test.go`
- **Verify:** `go test ./hscontrol/types ./hscontrol/servertest ./hscontrol -run 'Test(SSHCheck|Noise|Credential)' -count=1`.

### FP-015 — Deliberate removals (negative list)

- **Author:** Doni Arsy
- **Last known good:** `25350a6d`, `d290acea`
- **Protected paths:** `.gitignore` (`*.md`), removed root agent docs,
  `CODE_OF_CONDUCT.md`, `CLAUDE.md`, some upstream Dockerfiles/workflows.
- **Required tokens:** `*.md` in `.gitignore`.
- **Contract:** Generated agent-instruction and implementation-summary Markdown
  files were intentionally removed from tracking. New Markdown files must be
  added with `git add -f`. Required project docs remain tracked.
- **Conflict rule:** Do **not** restore removed files unless explicitly
  requested. Do **not** remove `*.md` from `.gitignore` without a decision.
- **Restore:** Not applicable. This is a do-not-restore list.
- **Verify:** `git check-ignore -v docs/MERGE-PRESERVATION.md` should show the
  ignore rule, while `git ls-files docs/MERGE-PRESERVATION.md` still lists it.

### FP-016 — Headplane gitlink selection

- **Author:** Doni Arsy (parent-repo gitlink updates)
- **Last known good:** intended gitlink recorded in the merge decision log
- **Protected paths:** `headplane` gitlink, `headplane/docs/MERGE-PRESERVATION.md`,
  `headplane/scripts/check-fork-features.sh`, `headplane/lefthook.yml`,
  `headplane/.github/workflows/build.yaml`.
- **Required tokens:** `check:fork`, `localAdminContext`, `qr-scanner`,
  `update-check`.
- **Contract:** The parent repo pins a Headplane commit that contains all
  submodule-side fork features. Upstream merges must not reset this gitlink to
  an upstream-only commit.
- **Conflict rule:** If the gitlink changes during a merge, compare the old and
  new submodule commits. Accept the new one only if `pnpm run check:fork`
  passes and all submodule features are present.
- **Restore:** `git checkout <last-good> -- headplane` then
  `git submodule update --init --recursive`.
- **Verify:** `git ls-tree HEAD headplane`, `git submodule status`, and
  `git -C headplane pnpm run check:fork`.

### FP-017 — Legacy fork config key aliases

- **Author:** Denny Lastpaste
- **Last known good:** `7aa662f2`
- **Protected paths:** `hscontrol/config/keys.go`, `hscontrol/config/load.go`,
  `hscontrol/config/load_test.go`, `CHANGELOG.md`, `docs/troubleshooting.md`.
- **Required tokens:** `legacyAliases`, `applyLegacyAliases`,
  `derp.server.auto_update_enabled`, `derp.server.update_frequency`,
  `derp.server.automatically_add_embedded_derp_region`,
  `disable_check_updates`, `derp.refresh_interval`,
  `node.routes.probe_interval`, `node.routes.probe_timeout`.
- **Contract:** Existing fork configs using the pre-refactor key locations must
  keep loading. Legacy DERP refresh keys rewrite to `derp.refresh_interval`;
  embedded DERP region config rewrites to `derp.server.add_region_to_map`;
  `disable_check_updates` is inverted into `check_updates`; route probe keys
  rewrite to `node.routes.ha.probe_interval` and
  `node.routes.ha.probe_timeout`. Each emits one deprecation warning. If both
  legacy and current keys are present, the current key wins.
- **Conflict rule:** Never accept an upstream config-loader change that removes
  `legacyAliases` or `applyLegacyAliases` without an explicit retirement entry
  in the decision log. Keep all six aliases and their regression tests.
- **Restore:** `git checkout 7aa662f2 -- hscontrol/config/keys.go hscontrol/config/load.go hscontrol/config/load_test.go`
- **Verify:** `go test ./hscontrol/config -run '^TestConfigSource$' -count=1`
  and `headscale check config -f <config-with-legacy-keys>`.

### FP-018 — Headplane custom groups and notes

- **Author:** Denny Lastpaste
- **Status:** Active — **DO NOT REMOVE**
- **Last known good:** `776b068` (custom groups/notes) plus the follow-up
  commit for owner-group inheritance and group filters.
- **Protected paths:** `headplane/app/server/annotations.ts`,
  `headplane/app/utils/annotations.ts`, `headplane/app/server/db/schema.ts`,
  `headplane/app/server/context.ts`,
  `headplane/drizzle/20261218000000_add_resource_annotations/migration.sql`,
  `headplane/app/components/metadata-dialog.tsx`,
  `headplane/app/components/metadata-display.tsx`,
  `headplane/app/components/textarea.tsx`,
  `headplane/app/components/filter-dropdown.tsx`,
  `headplane/app/routes/machines/`, `headplane/app/routes/users/`,
  `headplane/docs/MERGE-PRESERVATION.md`, `docs/MERGE-PRESERVATION.md`,
  `headplane/SCHEMA.md`, `headplane/docs/SPECIFICATION.md`,
  `headplane/docs/features/acls.mdx`.
- **Required tokens:** `resource_annotations`, `resourceAnnotations`,
  `annotationsContext`, `createAnnotationService`, `update_metadata`,
  `resolveMachineAnnotation`, `MetadataDialog`, `GroupChips`, `NotePreview`,
  `filterGroup`, `20261218000000_add_resource_annotations`.
- **Contract:** Machines and Headscale users store Headplane-local custom
  **Groups** and an editable **Note** in SQLite table `resource_annotations`,
  keyed by `(resource_type, resource_id)` for `"machine"` or
  `"headscale_user"`. This metadata is separate from Headscale ACL policy
  groups and tags; the ACL editor remains **Edit ACL groups**. Group names are
  1–40 characters without control characters, notes are at most 1000
  characters, and empty groups plus an empty note delete the row. Deleting a
  machine or Headscale user through Headplane removes its annotation.
  A machine with no custom groups of its own inherits its owning Headscale
  user's groups via `resolveMachineAnnotation`; its own groups override that
  inheritance once set, and tagged-devices users are excluded. The Machines
  table and Unlinked Headscale Users table both expose a custom-group filter
  (`?group=...`).
- **Conflict rule:** Keep the schema table, Drizzle migration, annotation
  service, `annotationsContext`, both `update_metadata` action intents, delete
  cleanup, inherited groups, metadata dialog/chips/note UI, group filters,
  tests, and docs. Upstream rewrites of the Machines/Users route files,
  `context.ts`, or `schema.ts` can silently drop these; merge by hand and
  re-apply the annotation loading and action wiring. Never delete the
  migration and never stop distinguishing custom Groups from ACL groups.
- **Restore:** `git checkout <last-good> -- headplane` to restore the pinned
  submodule, then in `headplane`:
  `git checkout <submodule-last-good> -- app/server/annotations.ts app/utils/annotations.ts app/server/db/schema.ts app/server/context.ts drizzle/20261218000000_add_resource_annotations app/components/metadata-dialog.tsx app/components/metadata-display.tsx app/components/textarea.tsx app/components/filter-dropdown.tsx app/routes/machines app/routes/users`.
  Also restore `headplane/docs/MERGE-PRESERVATION.md` and this file.
- **Verify:** `git -C headplane pnpm run check:fork`;
  `git -C headplane pnpm exec vitest run --project unit tests/unit/utils/annotations.test.ts tests/unit/server/annotations.test.ts`;
  integration tests `tests/integration/headplane/machines.test.ts` and
  `tests/integration/headplane/users.test.ts`; and `git -C headplane pnpm run build`.

### FP-019 — Pending registration approval

- **Author:** Denny Lastpaste
- **Status:** Active — **DO NOT REMOVE**
- **Protected paths:** `hscontrol/state/state.go`,
  `hscontrol/api/v1/auth.go`, `hscontrol/auth.go`,
  `hscontrol/apiv1_auth_test.go`, `hscontrol/state/auth_cache_test.go`,
  `headplane/app/routes/api/registrations.ts`,
  `headplane/app/layout/pending-registrations.tsx`,
  `headplane/app/layout/app.tsx`,
  `headplane/app/types/PendingRegistration.ts`,
  `headplane/app/server/headscale/api/resources/auth.ts`,
  `headplane/app/server/headscale/api/capabilities.ts`,
  `headplane/app/server/headscale/live-store.ts`,
  `headplane/app/server/context.ts`, `headplane/app/server/audit/index.ts`,
  `headplane/app/routes.ts`,
  `headplane/app/routes/util/live.ts`,
  `headplane/app/utils/live-data.tsx`,
  `headplane/tests/unit/headscale/auth-api.test.ts`,
  `headplane/tests/integration/headplane/machines.test.ts`,
  `headplane/scripts/check-fork-features.sh`,
  `headplane/docs/MERGE-PRESERVATION.md`, `docs/MERGE-PRESERVATION.md`.
- **Required tokens:** `PendingRegistrations`, `listPendingRegistrations`,
  `GET /api/v1/auth/pending`, `pendingRegistrationsResource`,
  `pendingRegistrationsSupported`, `v1/auth/pending`, `v1/auth/register`,
  `v1/auth/reject`, `Incoming authentication`, `machine.reject`,
  `TestAPIV1AuthPendingFullRouter`, `Sending SSE event`,
  `serving pending registrations`, `needsRevalidateRef`, `hasConnectedRef`.
- **Contract:** Headscale exposes `GET /api/v1/auth/pending` (admin API key or
  `devices:core` OAuth scope) listing interactive node registrations still
  waiting for a verdict: `authId`, `hostname`, `os`, `requestedTags`,
  `machineKey`, `nodeKey`, `expiresAt`. The auth ID is returned raw because the
  authenticated administrator needs it to accept or reject; it is never logged.
  `TestAPIV1AuthPendingFullRouter` covers the endpoint through the full HTTP
  router with a real API key, so a regression in routing or mounting fails the
  test even if the Huma handler alone still works.
  Headplane polls the endpoint through the `pendingRegistrations` live-store
  resource (1 s), pushes the change over the existing `/events/live` SSE stream,
  and the app layout renders a modal popup for users with `write_machines`. The
  admin selects a Headscale user and submits `intent=accept` (calls
  `POST /api/v1/auth/register`) or `intent=reject` (calls
  `POST /api/v1/auth/reject`) to `/api/registrations`. Both actions are audited
  (`machine.register` / `machine.reject`). The capability
  `pendingRegistrationsSupported` is true for fork builds (`1.x`) and unknown
  versions; `listPending()` treats a 404 as an empty list so upstream Headscale
  degrades gracefully.
  For debugging, `app/routes/util/live.ts` logs every SSE event it sends
  (`hello`, `changed`, heartbeat) and connect/disconnect at `info`, while
  Headscale logs every pending response (`serving pending registrations` with
  count and hostnames) and includes the hostname in
  `starting node registration`.
  `app/utils/live-data.tsx` must keep deferred revalidation
  (`needsRevalidateRef`) and reconnect catch-up (`hasConnectedRef`): without
  them a change that arrives mid-revalidation, or while a dialog pauses live
  data, is lost until the pending list changes again.
- **Conflict rule:** Keep the state method, the v1 endpoint, the live-store
  resource, the `/api/registrations` action route, the layout loader wiring, the
  popup component, the capability flag, the audit action, the SSE send logging,
  and the deferred/reconnect revalidation in `live-data.tsx`. Upstream rewrites
  of `hscontrol/api/v1/auth.go`, `hscontrol/state/state.go`, `hscontrol/auth.go`,
  `headplane/app/layout/app.tsx`, `headplane/app/utils/live-data.tsx`,
  `headplane/app/routes/util/live.ts`, `headplane/app/server/context.ts`, or
  `headplane/app/routes.ts` can silently drop them; merge by hand and re-apply.
  Never remove the `devices:core` scope from the pending endpoint.
- **Restore:** `git checkout <last-good> -- hscontrol/state/state.go
  hscontrol/api/v1/auth.go hscontrol/auth.go hscontrol/apiv1_auth_test.go
  hscontrol/state/auth_cache_test.go`, then in `headplane`:
  `git checkout <submodule-last-good> -- app/routes/api/registrations.ts app/layout/pending-registrations.tsx app/layout/app.tsx app/types/PendingRegistration.ts app/types/index.ts app/server/headscale/api/resources/auth.ts app/server/headscale/api/capabilities.ts app/server/headscale/live-store.ts app/server/context.ts app/server/audit/index.ts app/routes.ts app/routes/util/live.ts app/utils/live-data.tsx tests/unit/headscale/auth-api.test.ts tests/integration/headplane/machines.test.ts scripts/check-fork-features.sh docs/MERGE-PRESERVATION.md`.
  Also restore this file.
- **Verify:** `go test ./hscontrol/state -run 'TestPendingRegistrations$'`;
  `go test ./hscontrol -run 'TestAPIV1AuthPending$'`;
  `go test ./hscontrol -run 'TestAPIV1AuthPendingFullRouter$'`;
  `git -C headplane pnpm run check:fork`;
  `git -C headplane pnpm exec vitest run --project unit tests/unit/headscale/auth-api.test.ts tests/unit/routes/live.test.ts tests/unit/routes/live-loader.test.ts`;
  integration tests `tests/integration/headplane/machines.test.ts`.

### FP-020 — Pending route approval

- **Author:** Denny Lastpaste
- **Status:** Active — **DO NOT REMOVE**
- **Protected paths:** `hscontrol/state/state.go`,
  `hscontrol/api/v1/nodes.go`, `hscontrol/state/autoapprove_test.go`,
  `hscontrol/apiv1_nodes_test.go`,
  `headplane/app/routes/api/routes.ts`,
  `headplane/app/layout/pending-routes.tsx`,
  `headplane/app/layout/pending-registrations.tsx`,
  `headplane/app/layout/app.tsx`,
  `headplane/app/types/PendingRoute.ts`,
  `headplane/app/server/headscale/api/resources/nodes.ts`,
  `headplane/app/server/headscale/api/capabilities.ts`,
  `headplane/app/server/headscale/live-store.ts`,
  `headplane/app/server/rejected-routes.ts`,
  `headplane/app/server/db/schema.ts`,
  `headplane/app/server/context.ts`, `headplane/app/server/audit/index.ts`,
  `headplane/app/routes.ts`, `headplane/app/routes/audit/overview.tsx`,
  `headplane/app/utils/live-data.tsx`, `headplane/app/components/dialog.tsx`,
  `headplane/drizzle/20261221000000_add_rejected_routes/migration.sql`,
  `headplane/tests/unit/headscale/routes-api.test.ts`,
  `headplane/tests/integration/headplane/machines.test.ts`,
  `headplane/scripts/check-fork-features.sh`,
  `headplane/docs/MERGE-PRESERVATION.md`, `docs/MERGE-PRESERVATION.md`.
- **Required tokens:** `PendingRoutes`, `listPendingRoutes`,
  `GET /api/v1/node/routes/pending`, `pendingRoutesResource`,
  `pendingRoutesSupported`, `v1/node/routes/pending`,
  `Incoming route advertisement`, `machine.route_reject`, `rejected_routes`,
  `rejectedRoutesContext`, `routeKey`, `TestAPIV1NodePendingRoutes`,
  `TestPendingRoutes`.
- **Contract:** Headscale exposes `GET /api/v1/node/routes/pending` (admin API
  key or `devices:core` OAuth scope) listing routes announced by nodes that are
  not approved: `nodeId`, `nodeName`, `givenName`, `userId`, `userName`,
  `route`, `isExit`. `State.PendingRoutes()` computes announced minus
  `AllApprovedRoutes()` and includes exit routes. Headplane polls the endpoint
  through the `pendingRoutes` live-store resource (1 s), pushes the change over
  `/events/live`, and the app layout renders a `PendingRoutes` popup for users
  with `write_machines`. The admin accepts (calls
  `POST /api/v1/node/{id}/approve_routes` with the route appended) or rejects
  (records the route in Headplane's `rejected_routes` table so it is not offered
  again). Both actions are audited (`machine.routes` / `machine.route_reject`).
  The capability `pendingRoutesSupported` is true for fork builds (`1.x`) and
  unknown versions; `listPendingRoutes()` treats a 404 as an empty list.
  `LiveDataProvider` pause/resume is reference-counted and `Dialog` pauses on
  open and resumes on cleanup, so the registration and route popups do not
  cancel each other's pause.
  `headplane/app/server/context.ts` must register `pendingRoutesResource` in
  `createLiveStore([...])`; without it `get()` throws
  `LiveStore: unknown resource "pendingRoutes"`, the layout loader swallows the
  error, and the popup silently never appears. `check:fork` and
  `merge-preservation.test.ts` guard this registration.
- **Conflict rule:** Keep the state method, the v1 endpoint, the live-store
  resource, the `/api/routes` action route, the `PendingRoutes` popup, the
  `rejected_routes` table and service, the capability flag, and the audit
  action. Upstream rewrites of `hscontrol/api/v1/nodes.go`,
  `hscontrol/state/state.go`, `headplane/app/layout/app.tsx`,
  `headplane/app/utils/live-data.tsx`, `headplane/app/components/dialog.tsx`,
  `headplane/app/server/context.ts`, or `headplane/app/routes.ts` can silently
  drop them; merge by hand and re-apply. In particular, keep
  `pendingRoutesResource` in the `createLiveStore([...])` array in
  `context.ts`. Never remove the `devices:core` scope from the pending endpoint.
- **Restore:** `git checkout <last-good> -- hscontrol/state/state.go
  hscontrol/api/v1/nodes.go hscontrol/state/autoapprove_test.go
  hscontrol/apiv1_nodes_test.go`, then in `headplane`:
  `git checkout <submodule-last-good> -- app/routes/api/routes.ts app/layout/pending-routes.tsx app/layout/pending-registrations.tsx app/layout/app.tsx app/types/PendingRoute.ts app/types/index.ts app/server/headscale/api/resources/nodes.ts app/server/headscale/api/capabilities.ts app/server/headscale/live-store.ts app/server/rejected-routes.ts app/server/db/schema.ts app/server/context.ts app/server/audit/index.ts app/routes.ts app/routes/audit/overview.tsx app/utils/live-data.tsx app/components/dialog.tsx drizzle/20261221000000_add_rejected_routes tests/unit/headscale/routes-api.test.ts tests/integration/headplane/machines.test.ts scripts/check-fork-features.sh docs/MERGE-PRESERVATION.md`.
  Also restore this file.
- **Verify:** `go test ./hscontrol/state -run 'TestPendingRoutes$'`;
  `go test ./hscontrol -run 'TestAPIV1NodePendingRoutes$'`;
  `git -C headplane pnpm run check:fork`;
  `git -C headplane pnpm exec vitest run --project unit tests/unit/headscale/routes-api.test.ts`;
  integration tests `tests/integration/headplane/machines.test.ts`.

### FP-021 — Headplane machine attention, inventory export, and diagnostics

- **Author:** Denny Lastpaste
- **Status:** Active — **DO NOT REMOVE**
- **Protected paths:**
  `headplane/app/server/headscale/api/resources/nodes.ts`,
  `headplane/app/types/Machine.ts`, `headplane/app/utils/node-info.ts`,
  `headplane/app/utils/machine-overview.ts`,
  `headplane/app/utils/machine-export.ts`,
  `headplane/app/utils/machine-diagnostics.ts`,
  `headplane/app/components/tags/Attention.tsx`,
  `headplane/app/routes/machines/components/attention-summary.tsx`,
  `headplane/app/routes/machines/components/software-overview.tsx`,
  `headplane/app/routes/machines/components/export-menu.tsx`,
  `headplane/app/routes/machines/components/machine-filters.tsx`,
  `headplane/app/routes/machines/components/machine-row.tsx`,
  `headplane/app/routes/machines/hooks/use-machine-filter-params.ts`,
  `headplane/app/routes/machines/overview.tsx`,
  `headplane/app/routes/machines/machine.tsx`,
  `headplane/scripts/check-fork-features.sh`,
  `headplane/docs/MERGE-PRESERVATION.md`, `docs/MERGE-PRESERVATION.md`.
- **Required tokens:** `needsUpdate`, `isExpiringSoon`, `ATTENTION_MATCH`,
  `AttentionSummary`, `SoftwareOverview`, `ExportMenu`, `buildInventoryRows`,
  `formatMachineDiagnostics`, `attention-summary.tsx`, `machine-export.ts`.
- **Contract:** Headplane's v0 node client fills `problems`, `updateAvailable`,
  and `approved` on each machine. The Machines page computes attention
  (`needsUpdate`, `isExpiringSoon`, `isUnapproved`, `hasProblems`), shows badges
  on rows, an `Attention` filter (`attention` query parameter), a summary card
  with counts, and a software overview with counts by Tailscale version and OS
  plus machines behind the latest version. The filtered list exports as CSV or
  JSON from the browser (no schema change), and the machine detail page copies
  `formatMachineDiagnostics`, which includes version, OS, expiry, routes,
  problems, and endpoints and never includes node, machine, or disco keys.
- **Conflict rule:** Keep the v0 client fields (`problems`, `updateAvailable`,
  `approved`) in `nodes.ts` and `Machine.ts` and the attention/export helpers.
  Upstream rewrites of `app/routes/machines/overview.tsx`,
  `app/routes/machines/machine.tsx`, `machine-row.tsx`, or
  `app/server/headscale/api/resources/nodes.ts` can silently drop the imports
  and wiring; merge by hand and re-apply.
- **Restore:** `git -C headplane checkout <submodule-last-good> -- app/server/headscale/api/resources/nodes.ts app/types/Machine.ts app/utils/node-info.ts app/utils/machine-overview.ts app/utils/machine-export.ts app/utils/machine-diagnostics.ts app/components/tags/Attention.tsx app/routes/machines/components/attention-summary.tsx app/routes/machines/components/software-overview.tsx app/routes/machines/components/export-menu.tsx app/routes/machines/components/machine-filters.tsx app/routes/machines/components/machine-row.tsx app/routes/machines/hooks/use-machine-filter-params.ts app/routes/machines/overview.tsx app/routes/machines/machine.tsx tests/unit/utils/node-info.test.ts tests/unit/utils/machine-overview.test.ts tests/unit/utils/machine-export.test.ts tests/unit/utils/machine-diagnostics.test.ts tests/component/attention-summary.test.tsx scripts/check-fork-features.sh docs/MERGE-PRESERVATION.md`.
  Also restore this file.
- **Verify:** `git -C headplane pnpm run check:fork`;
  `git -C headplane pnpm exec vitest run --project unit tests/unit/utils/node-info.test.ts tests/unit/utils/machine-overview.test.ts tests/unit/utils/machine-export.test.ts tests/unit/utils/machine-diagnostics.test.ts`;
  `git -C headplane pnpm exec vitest run --project component tests/component/attention-summary.test.tsx`.

### FP-022 — Headplane policy history, notifications, status page, bulk actions, and cleanup

- **Author:** Denny Lastpaste
- **Status:** Active — **DO NOT REMOVE**
- **Protected paths:**
  `headplane/app/server/policy-history.ts`,
  `headplane/app/server/notifications.ts`,
  `headplane/app/server/status-page.ts`,
  `headplane/app/utils/status-page.ts`,
  `headplane/app/utils/cleanup.ts`,
  `headplane/app/routes/status/page.tsx`,
  `headplane/app/routes/acls/components/policy-history.tsx`,
  `headplane/app/routes/acls/components/cleanup-report.tsx`,
  `headplane/drizzle/20270101000000_add_policy_history/migration.sql`,
  `headplane/drizzle/20270101000001_add_notification_state/migration.sql`,
  `headplane/app/routes/acls/acl-action.ts`,
  `headplane/app/routes/acls/acl-loader.ts`,
  `headplane/app/routes/acls/overview.tsx`,
  `headplane/app/routes/machines/machine-actions.ts`,
  `headplane/app/routes/machines/components/bulk-actions.tsx`,
  `headplane/app/server/headscale/api/resources/nodes.ts`,
  `headplane/app/server/headscale/api/capabilities.ts`,
  `headplane/app/server/config/config-schema.ts`,
  `headplane/app/server/context.ts`,
  `headplane/app/routes.ts`,
  `headplane/scripts/check-fork-features.sh`,
  `headplane/docs/MERGE-PRESERVATION.md`, `docs/MERGE-PRESERVATION.md`.
- **Required tokens:** `policy_history`, `notification_state`,
  `createPolicyHistoryService`, `createNotificationService`,
  `isStatusTokenValid`, `buildStatusSummary`, `buildCleanupReport`,
  `batch_approve`, `batch_approve_routes`, `nodeApprovalSupported`,
  `status_page`, `notifications`.
- **Contract:** Every saved ACL policy version is stored in `policy_history`
  with a timestamp and optional note; the ACL History tab compares and restores
  versions (a restore is recorded as a new entry). The Cleanup tab reports
  undeclared tags, ownerless tags, unused groups, and machines without expiry.
  Optional `notifications` send pending registration/route and expiry/update
  reminders to a generic webhook, ntfy, or Discord, deduplicated in
  `notification_state`. Optional `status_page` serves a token-gated
  `/status/<token>` page with aggregate data only. Bulk machine actions add
  approve (v0 node approval endpoint) and approve routes.
- **Conflict rule:** Keep the two migrations, the services, the ACL and machine
  wiring, and the `notifications`/`status_page` config sections. Upstream
  rewrites of `app/routes/acls/overview.tsx`, `app/routes/machines/overview.tsx`,
  `app/routes/machines/components/bulk-actions.tsx`, `app/server/context.ts`,
  `app/server/config/config-schema.ts`, or `app/routes.ts` can silently drop the
  imports and wiring; merge by hand and re-apply.
- **Restore:** `git -C headplane checkout <submodule-last-good> -- app/server/policy-history.ts app/server/notifications.ts app/server/status-page.ts app/utils/status-page.ts app/utils/cleanup.ts app/routes/status/page.tsx app/routes/acls/components/policy-history.tsx app/routes/acls/components/cleanup-report.tsx drizzle/20270101000000_add_policy_history drizzle/20270101000001_add_notification_state app/routes/acls/acl-action.ts app/routes/acls/acl-loader.ts app/routes/acls/overview.tsx app/routes/machines/machine-actions.ts app/routes/machines/components/bulk-actions.tsx app/server/headscale/api/resources/nodes.ts app/server/headscale/api/capabilities.ts app/server/config/config-schema.ts app/server/context.ts app/routes.ts tests/unit/server/policy-history.test.ts tests/unit/server/notifications.test.ts tests/unit/utils/status-page.test.ts tests/unit/utils/cleanup.test.ts tests/unit/headscale/routes-api.test.ts tests/component/bulk-actions.test.tsx scripts/check-fork-features.sh docs/MERGE-PRESERVATION.md`.
  Also restore this file.
- **Verify:** `git -C headplane pnpm run check:fork`;
  `git -C headplane pnpm exec vitest run --project unit tests/unit/server/policy-history.test.ts tests/unit/server/notifications.test.ts tests/unit/utils/status-page.test.ts tests/unit/utils/cleanup.test.ts tests/unit/headscale/routes-api.test.ts`;
  `git -C headplane pnpm exec vitest run --project component tests/component/bulk-actions.test.tsx`.

### FP-023 — Headscale lifecycle webhooks and v1 node compatibility fields

- **Author:** Denny Lastpaste
- **Status:** Active — **DO NOT REMOVE**
- **Protected paths:** `hscontrol/types/webhook.go`, `hscontrol/webhook.go`,
  `hscontrol/state/state.go`, `hscontrol/state/approval.go`,
  `hscontrol/api/v1/nodes.go`, `hscontrol/app.go`, `docs/usage/webhooks.md`,
  `docs/MERGE-PRESERVATION.md`.
- **Required tokens:** `node_registered`, `node_approved`, `node_expired`,
  `node_deleted`, `route_pending`, `route_approved`, `user_disabled`,
  `SetWebhookHook`, `emitWebhook`, `webhookMaxAttempts`, `clientVersion`,
  `problems`.
- **Contract:** Webhooks subscribe to node lifecycle events
  (`node_registered`, `node_approved`, `node_expired`, `node_deleted`), route
  lifecycle events (`route_pending`, `route_approved`), and `user_disabled`.
  `State` emits them through `SetWebhookHook`; `NewHeadscale` installs the
  dispatcher, which delivers asynchronously and retries transient failures
  (network errors, `429`, `5xx`) up to three times with exponential backoff.
  The deprecated v1 node response carries `clientVersion`, `os`, and
  `problems` from the same sources as v0.
- **Conflict rule:** Keep the new event types in `types/webhook.go`, the
  `Dispatch`/retry path in `webhook.go`, the `webhookHook` field and
  `emitWebhook` calls in `state`, the dispatcher wiring in `NewHeadscale`, and
  the three v1 node fields. Upstream rewrites of `state.go`, `approval.go`,
  `app.go`, or `api/v1/nodes.go` can drop the emits or fields; merge by hand
  and re-apply.
- **Restore:** `git checkout <last-good> -- hscontrol/types/webhook.go
  hscontrol/webhook.go hscontrol/state/state.go hscontrol/state/approval.go
  hscontrol/api/v1/nodes.go hscontrol/app.go hscontrol/webhook_test.go
  docs/usage/webhooks.md docs/MERGE-PRESERVATION.md`.
- **Verify:** `go test ./hscontrol -run
  'TestWebhook|TestComputeHMAC|TestAllWebhookEventTypes|TestLifecycleWebhookEvents'`;
  `go test ./hscontrol -run 'TestAPIV1Node|TestAPIV1AuthRegister'`;
  `go test ./hscontrol/state`.

## 4. One-Command Preservation Audit

Run this immediately after resolving merge conflicts and before committing the
merge. It checks paths, required tokens, migration IDs, and submodule
integration points. A failure means **stop and restore**.

```bash
FAILED=0
need_path() { [ -e "$1" ] || { echo "❌ missing path: $1"; FAILED=1; }; }
need_token() { grep -qF -- "$2" "$1" || { echo "❌ missing token '$2' in $1"; FAILED=1; }; }
need_count() {
  n=$(grep -cF -- "$2" "$1" || true)
  [ "$n" = "$3" ] || { echo "❌ expected $3 occurrence(s) of '$2' in $1, got $n"; FAILED=1; }
}

for p in \
  go.mod Dockerfile Makefile .github/workflows/deploy.yaml .goreleaser.yml \
  hscontrol/updatecheck hscontrol/api/v1/updatecheck.go \
  hscontrol/api/v1/derp.go hscontrol/api/v1/webhooks.go hscontrol/webhook.go \
  hscontrol/api/v1/machines.go hscontrol/qr hscontrol/qr_api.go \
  hscontrol/api/v1/serverinfo.go hscontrol/handlers.go \
  hscontrol/db/migrate_headplane.go hscontrol/db/migrate_webhooks.go \
  hscontrol/db/schema.sql hscontrol/types/types_clone.go \
  hscontrol/config/keys.go hscontrol/config/load.go \
  hscontrol/servertest/sshcheck_test.go hscontrol/noise_test.go \
  docs/MERGE-PRESERVATION.md SCHEMA.md docs/ref/extending.md \
  docs/usage/observability.md docs/usage/ui-guide.md \
  headplane/app/update-check headplane/app/components/qr-scanner \
  headplane/app/server/annotations.ts headplane/app/utils/annotations.ts \
  headplane/drizzle/20261218000000_add_resource_annotations/migration.sql \
  headplane/app/routes/api/registrations.ts \
  headplane/app/layout/pending-registrations.tsx \
  headplane/app/types/PendingRegistration.ts \
  headplane/app/routes/util/live.ts \
  headplane/app/utils/live-data.tsx \
  headplane/app/routes/api/routes.ts \
  headplane/app/layout/pending-routes.tsx \
  headplane/app/types/PendingRoute.ts \
  headplane/app/server/rejected-routes.ts \
  headplane/drizzle/20261221000000_add_rejected_routes/migration.sql \
  headplane/app/utils/machine-overview.ts \
  headplane/app/utils/machine-export.ts \
  headplane/app/utils/machine-diagnostics.ts \
  headplane/app/components/tags/Attention.tsx \
  headplane/app/routes/machines/components/attention-summary.tsx \
  headplane/app/routes/machines/components/software-overview.tsx \
  headplane/app/routes/machines/components/export-menu.tsx \
  headplane/app/server/policy-history.ts \
  headplane/app/server/notifications.ts \
  headplane/app/server/status-page.ts \
  headplane/app/utils/status-page.ts \
  headplane/app/utils/cleanup.ts \
  headplane/app/routes/status/page.tsx \
  headplane/app/routes/acls/components/policy-history.tsx \
  headplane/app/routes/acls/components/cleanup-report.tsx \
  headplane/drizzle/20270101000000_add_policy_history/migration.sql \
  headplane/drizzle/20270101000001_add_notification_state/migration.sql \
  headplane/scripts/check-fork-features.sh \
  headplane/docs/MERGE-PRESERVATION.md; do
  need_path "$p"
done

need_token go.mod 'module github.com/blackhiden/headscale'
need_token Dockerfile 'APP_VERSION'
need_token headplane/vite.config.ts '__COMMIT_HASH__'
need_token hscontrol/updatecheck/updatecheck.go 'DO NOT REMOVE'
need_token hscontrol/api/v1/updatecheck.go 'update-check'
need_token hscontrol/api/v1/derp.go 'getDerp'
need_token hscontrol/webhook.go 'X-Headscale-Signature'
need_token hscontrol/api/v1/machines.go 'machine_approve_bulk'
need_token hscontrol/types/users.go 'OIDCGroups'
need_token hscontrol/policy/v2/types.go 'Groups.ContainsOrOIDC'
need_token hscontrol/qr/payload.go 'headscale-registration'
need_token hscontrol/api/v1/serverinfo.go 'getServerInfo'
need_token hscontrol/handlers.go 'ReadyHandler'
need_token hscontrol/types/types_clone.go 'src.User.Clone()'
need_token hscontrol/servertest/sshcheck_test.go 'testify/assert'
need_token hscontrol/noise_test.go 'capver'
need_token hscontrol/config/keys.go 'derp.server.auto_update_enabled'
need_token hscontrol/config/keys.go 'derp.server.automatically_add_embedded_derp_region'
need_token hscontrol/config/keys.go 'disable_check_updates'
need_token hscontrol/config/load.go 'applyLegacyAliases'
need_token docs/ref/extending.md 'Extension points'
need_token docs/usage/observability.md 'headscale_updatecheck_requests_total'
need_token docs/usage/ui-guide.md 'EmptyState'
need_token .gitignore '*.md'

need_count hscontrol/db/db.go '202609291402-add-oidc-groups-to-users' 1
need_count hscontrol/db/db.go '202609301000-create-webhooks-table' 1
need_count hscontrol/db/db.go '202610050900-repair-headplane-schema' 1
need_count hscontrol/db/db.go '202610050930-normalize-headplane-indexes' 1
need_count hscontrol/db/db.go '202610031721-create-headplane-users' 1

need_token headplane/app/routes/auth/login/action.ts 'localAdminContext'
need_token headplane/app/routes/auth/login/page.tsx 'name="password"'
need_token headplane/app/server/context.ts 'buildLocalAdmin'
need_token headplane/app/server/db/schema.ts "'password'"
need_token headplane/app/server/web/auth.ts 'createPasswordSession'
need_token headplane/app/routes/machines/scan-qr.tsx 'scan-qr'
need_token headplane/app/server/annotations.ts 'resourceAnnotations'
need_token headplane/app/server/db/schema.ts 'resource_annotations'
need_token headplane/app/utils/annotations.ts 'resolveMachineAnnotation'
need_token headplane/app/routes/machines/machine-actions.ts 'update_metadata'
need_token headplane/app/routes/users/user-actions.ts 'update_metadata'
need_token headplane/app/routes/machines/overview.tsx 'filterGroup'
need_token headplane/app/routes/users/overview.tsx 'filterGroup'
need_token headplane/app/components/metadata-dialog.tsx 'update_metadata'
need_token hscontrol/api/v1/auth.go 'listPendingRegistrations'
need_token hscontrol/api/v1/auth.go 'serving pending registrations'
need_token hscontrol/auth.go 'starting node registration'
need_token hscontrol/apiv1_auth_test.go 'TestAPIV1AuthPendingFullRouter'
need_token hscontrol/state/state.go 'PendingRegistrations'
need_token headplane/app/routes/api/registrations.ts 'pendingRegistrationsResource'
need_token headplane/app/layout/pending-registrations.tsx 'Incoming authentication'
need_token headplane/app/server/headscale/live-store.ts 'pendingRegistrationsResource'
need_token headplane/app/server/headscale/api/resources/auth.ts 'v1/auth/pending'
need_token headplane/app/routes/util/live.ts 'Sending SSE event'
need_token headplane/app/utils/live-data.tsx 'needsRevalidateRef'
need_token headplane/app/utils/live-data.tsx 'hasConnectedRef'
need_token hscontrol/api/v1/nodes.go 'listPendingRoutes'
need_token hscontrol/state/state.go 'PendingRoutes'
need_token hscontrol/apiv1_nodes_test.go 'TestAPIV1NodePendingRoutes'
need_token headplane/app/routes/api/routes.ts 'pendingRoutesResource'
need_token headplane/app/layout/pending-routes.tsx 'Incoming route advertisement'
need_token headplane/app/server/headscale/live-store.ts 'pendingRoutesResource'
need_token headplane/app/server/headscale/api/resources/nodes.ts 'v1/node/routes/pending'
need_token headplane/app/server/rejected-routes.ts 'rejectedRoutes'
need_token headplane/app/server/db/schema.ts 'rejected_routes'
need_token headplane/app/server/audit/index.ts 'machine.route_reject'
need_token headplane/app/utils/node-info.ts 'ATTENTION_MATCH'
need_token headplane/app/routes/machines/overview.tsx 'AttentionSummary'
need_token headplane/app/routes/machines/machine.tsx 'formatMachineDiagnostics'
need_token headplane/app/server/policy-history.ts 'createPolicyHistoryService'
need_token headplane/app/server/notifications.ts 'createNotificationService'
need_token headplane/app/server/status-page.ts 'isStatusTokenValid'
need_token headplane/app/utils/status-page.ts 'buildStatusSummary'
need_token headplane/app/utils/cleanup.ts 'buildCleanupReport'
need_token headplane/app/routes/status/page.tsx 'isStatusTokenValid'
need_token headplane/app/routes/acls/acl-action.ts 'policyHistory.record'
need_token headplane/app/routes/acls/overview.tsx 'PolicyHistory'
need_token headplane/app/routes/machines/machine-actions.ts 'batch_approve_routes'
need_token headplane/app/routes/machines/components/bulk-actions.tsx 'batch_approve'
need_token headplane/app/server/headscale/api/resources/nodes.ts 'headscale/v0/nodes'
need_token headplane/app/server/headscale/api/capabilities.ts 'nodeApprovalSupported'
need_token headplane/app/server/config/config-schema.ts 'status_page'
need_token headplane/app/server/context.ts 'createNotificationService'
need_token headplane/app/routes.ts '/status/:token'
need_token headplane/package.json 'check:fork'
need_token hscontrol/types/webhook.go 'node_registered'
need_token hscontrol/types/webhook.go 'route_pending'
need_token hscontrol/types/webhook.go 'user_disabled'
need_token hscontrol/webhook.go 'webhookMaxAttempts'
need_token hscontrol/state/state.go 'SetWebhookHook'
need_token hscontrol/state/state.go 'emitWebhook'
need_token hscontrol/api/v1/nodes.go 'clientVersion'
need_token hscontrol/api/v1/nodes.go 'problems'

echo "HEAD gitlink:  $(git ls-tree HEAD headplane)"
echo "Submodule:     $(git submodule status)"
echo "Upstream drift:"
git diff --name-status upstream/main...HEAD | head -80

if [ "$FAILED" -ne 0 ]; then
  echo "🚨 PRESERVATION AUDIT FAILED — do not commit the merge."
  exit 1
fi
echo "✅ Preservation audit passed."
```

Then run the feature-specific verification commands from the cards and:

```bash
git -C headplane pnpm run check:fork
go build ./cmd/headscale
go test ./hscontrol/...
```

## 5. Merge protocol

### Before

- [ ] Record `git rev-parse origin/main`, `git rev-parse HEAD`, and
      `git ls-tree HEAD headplane` in `session.md`.
- [ ] Create a backup branch: `git checkout -b backup/pre-merge-$(date +%Y%m%d)`.
- [ ] Run the audit in section 4 on the pre-merge tree; it must pass.
- [ ] Review `git diff --name-status upstream/main...origin/main`.
- [ ] List every upstream deletion or rename that touches a `FP-*` path.

### During

- [ ] For fork-owned files, keep the fork version.
- [ ] For shared files, merge manually and preserve the fork block named in the
      card's **Contract**.
- [ ] Never run `git checkout --theirs` on a protected path.
- [ ] Use `git checkout --ours` only for fork-owned files, never for shared
      files such as `hscontrol/app.go`, `hscontrol/db/db.go`, or
      `headplane/app/server/context.ts`.
- [ ] Restore deleted files with the **Restore** command in the relevant card.
- [ ] Keep migration order immutable; append new migrations only.

### After

- [ ] Run the section 4 audit. Any failure blocks the merge.
- [ ] Run `git -C headplane pnpm run check:fork`.
- [ ] Run the **Verify** command from every affected card.
- [ ] Run `go build ./cmd/headscale` and `go test ./hscontrol/...`.
- [ ] Update `CHANGELOG.md`, `session.md`, and the decision log below.
- [ ] Commit with a message that names the reviewed `FP-*` IDs.

## 6. Red flags and immediate action

| Symptom after merge | Feature | Immediate action |
| --- | --- | --- |
| `hscontrol/updatecheck/` missing | `FP-002` | Restore the whole directory and API handler |
| `go.mod` says `github.com/juanfont/headscale` | `FP-001` | Restore fork module path and imports |
| `hscontrol/api/v1/derp.go` missing | `FP-003` | Restore from `b0764611` |
| Webhook migration ID missing or duplicated | `FP-004` | Restore migration and `schema.sql` |
| `machine_approve_bulk` absent | `FP-005` | Restore `machines.go` and generated client |
| `headplane` gitlink changed | `FP-016` | Compare commits; run `check:fork` before accepting |
| `oidc_groups` or `oidcGroups` absent | `FP-007` | Restore type, migration, policy, and API fields |
| `hscontrol/qr/` missing | `FP-009` | Restore QR package and templates |
| `/ready` or `ReadyHandler` absent | `FP-011` | Restore handler and route |
| `docs/MERGE-PRESERVATION.md` deleted | `FP-013` | Restore from backup branch or git history |
| Custom Groups/Note columns, `resource_annotations`, or `update_metadata` absent | `FP-018` | Restore annotation service/migration, re-apply route/action/UI changes, and run `git -C headplane pnpm run check:fork` |
| `/api/v1/auth/pending`, `PendingRegistrations`, or the pending popup absent | `FP-019` | Restore state method, v1 endpoint, live-store resource, `/api/registrations` action, and popup; run `git -C headplane pnpm run check:fork` |
| `TestAPIV1AuthPendingFullRouter`, `Sending SSE event`, or `needsRevalidateRef` absent | `FP-019` | Restore full-router test, SSE send logging, and deferred/reconnect revalidation; run `git -C headplane pnpm run check:fork` |
| `/api/v1/node/routes/pending`, `PendingRoutes`, `rejected_routes`, or the route popup absent | `FP-020` | Restore state method, v1 endpoint, live-store resource, `/api/routes` action, `rejected_routes` migration/service, and popup; run `git -C headplane pnpm run check:fork` |
| Machine attention badges, Attention summary, export menu, or diagnostics button absent | `FP-021` | Restore the v0 node fields, attention/export/diagnostics helpers, and Machines wiring; run `git -C headplane pnpm run check:fork` |
| `*.md` removed from `.gitignore` | `FP-015` | Restore ignore rule unless explicitly retired |

## 7. Merge decision log

Append one row for every upstream merge. Never delete old rows.

| Date | Upstream SHA | Merge commit | FP IDs reviewed | Deletions accepted | Restores | Audit | Operator |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 2026-11-22 | `9ef033c7` | `3c788b7a` | `FP-001`–`FP-016` | none | none | baseline | Cline |
| 2026-11-23 | `0c304b06` | `9a56c617` | `FP-001`–`FP-016` | `.github/workflows/docs-deploy.yml`, `.github/workflows/version-bump.yml`, `nix/example-configuration.nix` | `headplane` gitlink restored to `9b8bfc2c` | PASS | Cline |
| 2026-11-23 | `160d8d2e` | `4992e42b` | `FP-001`–`FP-017` | none | none | PASS | Cline |
| 2026-11-27 | `d9bf885c` | this commit | `FP-001`–`FP-017` | none | none | PASS | Cline |
| 2026-11-28 | `00822e63` | this commit | `FP-001`–`FP-017` | none | none | PASS | Cline |
| 2026-12-08 | `01eff91a` | `2c379c8d` | `FP-001`–`FP-017` | none | none | PASS | Cline |
| 2026-12-11 | `ab0b280fcdabb1509adfb4c2b3031a3d5fb7618e` | this merge | `FP-001`–`FP-017` | none | module/import conflict resolutions; FP-017 refresh interval compatibility | PASS | Cline |
| 2026-12-19 | `91d5cce379c2f5ad91ade49765eb5c0a6cafd102` | this merge | `FP-001`–`FP-018` | none | module/import conflict resolutions; fork RBAC, OIDC-group policy parsing, disabled-user guard, legacy config aliases | PASS | Cline |
| 2026-12-22 | `69349bdcd3f301592a8c364491109876859ac257` | this merge | `FP-001`–`FP-019` | none | module/import conflict resolutions; go.mod/go.sum reconciled with upstream dependencies; generated clients/config docs refreshed; headplane gitlink bumped to `49ff162c` for FP-019 preservation updates | PASS | Cline |
| 2026-12-24 | `69349bdcd3f301592a8c364491109876859ac257` | none (already up to date) | `FP-001`–`FP-019` | none | none | PASS | Cline |

Feature addition (2026-12-20): `FP-019` pending registration approval was added
outside an upstream merge. It adds `GET /api/v1/auth/pending`, the
`PendingRegistrations` state snapshot, the Headplane `pendingRegistrations`
live-store resource, the `/api/registrations` action route, and the
`PendingRegistrations` popup. No upstream merge was involved; the preservation
audit and `pnpm run check:fork` pass.
Follow-up (2026-12-21): `TestAPIV1AuthPendingFullRouter` covers the endpoint
through the full HTTP router; `app/routes/util/live.ts` logs every SSE event
(`Sending SSE event`), Headscale logs each pending response
(`serving pending registrations`) and the registration hostname, and
`app/utils/live-data.tsx` defers a revalidation that arrives mid-flight and
catches up on reconnect. The capability accepts fork `1.x` versions. Rebuild
both containers after pulling the changes.

Feature addition (2026-12-22): `FP-020` pending route approval was added
outside an upstream merge. It adds `GET /api/v1/node/routes/pending`, the
`PendingRoutes` state snapshot, the Headplane `pendingRoutes` live-store
resource, the `/api/routes` action route, the `PendingRoutes` popup, and the
`rejected_routes` table/service. `LiveDataProvider` pause/resume is now
reference-counted and `Dialog` pauses on open and resumes on cleanup so the
registration and route popups do not cancel each other. No upstream merge was
involved; the preservation audit and `pnpm run check:fork` pass.

Feature addition (2027-01-01): `FP-021` Headplane machine attention, inventory
export, and diagnostics were added outside an upstream merge. They add the v0
node fields (`problems`, `updateAvailable`, `approved`) to the machines API
client, attention helpers and badges, an Attention filter and summary card, a
Tailscale version/OS overview, CSV/JSON inventory export, and a copyable
per-machine diagnostic summary. No schema or agent change; the preservation
audit and `pnpm run check:fork` pass.

Fix (2026-12-29): the pending route popup never appeared because
`pendingRoutesResource` was defined in `live-store.ts` but never added to the
`createLiveStore([...])` array in `headplane/app/server/context.ts`. The layout
loader's `get()` threw `LiveStore: unknown resource "pendingRoutes"`, the
`catch` swallowed it, and `pendingRoutes` stayed empty. Added the resource to
`createLiveStore`, plus guards in `scripts/check-fork-features.sh` and
`tests/unit/auth/merge-preservation.test.ts` that assert `context.ts` contains
`pendingRoutesResource` and `rejectedRoutesContext`. The Headscale endpoint and
state method were intact; the upstream merge did not touch `context.ts` or
`live-store.ts`.

Notes for the 2026-12-24 `69349bdcd` sync:

- `upstream/main` was already an ancestor of `dev` (merge base
  `69349bdcd3f301592a8c364491109876859ac257`), so `git merge upstream/main`
  reported "Already up to date" and no merge commit was created.
- Upstream changes accepted: none; there was nothing new upstream.
- Upstream changes rejected to preserve fork behavior: none.
- Features explicitly retired: none.
- The `headplane` gitlink remained `49ff162c8442f10cb14c83210d210c9e9367fd7c`.
  The submodule worktree carries an uncommitted local delta (`2ee560f64`,
  Headplane `v1.0.26` merged into its `dev`); it was left untouched and not
  included in the release.
- Validation: preservation audit PASS; `pnpm run check:fork` PASS;
  `go build ./cmd/headscale` PASS; `go vet ./...` PASS;
  `go test -gcflags='-e' -run '^$' ./...` PASS.
- Release result: `v1.1.18` created from `dev` via `git flow release start
  1.1.18` (branch `release/1.1.18`), merged into `main`, tagged `v1.1.18`,
  back-merged into `dev`, and the release branch was deleted.
- Follow-up work: none for fork feature preservation.

Notes for the 2026-12-19 `91d5cce37` merge:

- Upstream changes accepted: the 0.30 changelog restructure, YAML v4
  configuration parsing, `autogroup:member`/`autogroup:tagged` tag ownership,
  policy resolved-limit counting, the 90-column wrap, and the new upstream
  servertest captures.
- Upstream changes rejected to preserve fork behavior: none. The fork's v1 RBAC
  (`authMiddleware`), OIDC-group policy parsing (`unmarshalPolicyWithUsers`),
  disabled-user OIDC guard, legacy config aliases (`FP-017`), and module path
  were kept.
- Features explicitly retired: none.
- Conflicts resolved: `CHANGELOG.md` (upstream 0.30 intro and upgrade checklist
  plus the fork's Phase 11/12 sections), `docs/about/releases.md` (fork URLs
  plus upstream changelog paragraph), `hscontrol/api/v1/api.go` (fork RBAC
  condition), `hscontrol/apiv1_harness_test.go`, `hscontrol/app.go`,
  `hscontrol/config/generate.go`, `hscontrol/config/reference.go`,
  `hscontrol/db/versioncheck.go`, `hscontrol/dns/extrarecords.go`,
  `hscontrol/oidc.go` (fork disabled-user guard with upstream formatting),
  `hscontrol/policy/v2/policy.go` (`unmarshalPolicyWithUsers` with upstream
  formatting), `hscontrol/policy/v2/types.go`, `hscontrol/serve_test.go`,
  `hscontrol/templates/design.go` (fork `cssDefaultForegroundLight`),
  `hscontrol/templates/general.go`, and `hscontrol/types/users.go`
  (`ErrUserDisabled`).
- The `headplane` gitlink remained `75d4b1222aab65a0c50b77dbae5782e31b6086f0`.
- Validation: preservation audit PASS; `git diff --check` PASS;
  `pnpm run check:fork` PASS; `go build ./cmd/headscale` PASS;
  `go test -gcflags='-e' -run '^$' ./...` PASS; `go test ./hscontrol/policy/v2`,
  `./hscontrol/state`, `./hscontrol/types`, `./hscontrol/qr`, and the focused
  `hscontrol` API tests PASS. Pre-existing failures that reproduce on pre-merge
  `8e3ad35a8`: `hscontrol/config` (`TestBadConfigs`, `TestConfigCompat`,
  `TestRoundTrip` — missing `testdata/bad` and `testdata/compat`),
  `hscontrol/db` (`TestMigrationsKeepTheirSchema` — fork migrations lack golden
  files), and `hscontrol/updatecheck` (`TestFetchRemoteShortCommit_Success`,
  `TestFetchRemoteLatestRelease_Success` — test expects `blackhiden`, code
  defaults to `arsydoni4326-alt`).
- Follow-up work: none for fork feature preservation.

Notes for the 2026-12-22 `69349bdcd` merge:

- Upstream changes accepted: Go 1.27.5 and dependency updates, ML-DSA OIDC ID
  token support, the auth key terminology rename, `--columns='*'`, extra DNS
  record validation, DERP node order seeded by the Noise public key, `/admin`
  approval help gated by `node.device_approval`, tagged-node restart handling,
  and the 0.29.9 changelog.
- Upstream changes rejected to preserve fork behavior: none. The fork's module
  path, v1 RBAC, OIDC groups, legacy config aliases, QR registration, webhooks,
  update check, server info, readiness, and pending registration approval were
  kept.
- Features explicitly retired: none. The fork's deletion of
  `.github/workflows/version-bump.yml` (`FP-015`) was kept; upstream's
  modification of that file was not restored.
- Conflicts resolved: `.github/workflows/release.yml` (fork job structure and
  artifact upload plus upstream's Nix installer bump), `go.mod`/`go.sum`
  (upstream dependency graph with the fork module path and direct
  `skip2/go-qrcode`), `hscontrol/config/check_test.go` and
  `hscontrol/tasks_test.go` (fork module path plus upstream imports), and
  `hscontrol/oidc_mldsa_test.go` (fork module path). `gen/client/v2/client.gen.go`
  was regenerated with `make client` (oapi-codegen v2.9.0 drops `omitempty` on
  optional fields), `flakehashes.json` with `go run ./cmd/vendorhash update`,
  and the config docs with `go generate ./hscontrol/types/`.
- The `headplane` gitlink moved from `3920377808231d0ee6dc7e4cf2f8fa9b95eddbdb`
  to `49ff162c8442f10cb14c83210d210c9e9367fd7c` to include the FP-019
  preservation contract, check-script, and test updates; `pnpm run check:fork`
  PASS.
- Validation: preservation audit PASS; `git diff --check` PASS;
  `pnpm run check:fork` PASS; `go build ./cmd/headscale` PASS; `go vet ./...`
  PASS; `go test -gcflags='-e' -run '^$' ./...` PASS;
  `go test ./hscontrol/state`, `./hscontrol/types`, `./hscontrol/qr`,
  `./hscontrol/policy/v2`, and focused `hscontrol` API tests PASS. Pre-existing
  failures that reproduce on pre-merge `71f13f93c`: `hscontrol/config`
  (`TestBadConfigs`, `TestConfigCompat`, `TestRoundTrip` — missing
  `testdata/bad` and `testdata/compat`), `hscontrol/db`
  (`TestMigrationsKeepTheirSchema` — fork migrations lack golden files),
  `hscontrol/updatecheck` (`TestFetchRemoteShortCommit_Success`,
  `TestFetchRemoteLatestRelease_Success` — test expects `blackhiden`, code
  defaults to `arsydoni4326-alt`), `hscontrol` v1 parity tests
  (`TestAPIV1AuthRegister`, `TestAPIV1NodeGet`, `TestAPIV1NodeList`,
  `TestAPIV1NodeRegister`, `TestAPIV1ListPreAuthKeys`, `TestAPIV1CreateUser`,
  `TestAPIV1RenameUser`, `TestAPIV1ListUsers` — goldens lack the fork's
  `disabled` user field), `TestWebAuthPagesCarryTheID` (page prints
  `--auth-id` flags while the test expects positional arguments),
  `hscontrol/api/headscale/v0` (`TestRegistrationErrorsAnswered` — fork
  `ErrUserDisabled` is not listed), `hscontrol/api/v1` (`TestEveryFileMarked` —
  fork-added v1 files lack the `TODO(0.33)` mark), and `hscontrol/servertest`
  (`TestAPIv2`/`TestAPIv2DeviceApproval` need `tscli`/`tofu` from the nix dev
  shell; the full package exceeds the 10m default timeout, while
  `TestLogoutReloginWithPollChurn` passes alone).
- Follow-up work: none for fork feature preservation.

Notes for the 2026-12-08 `01eff91a` merge:

- Upstream changes accepted: the latest upstream configuration, policy,
  DERP, integration, documentation and workflow updates in merge commit
  `2c379c8d`.
- Upstream changes rejected to preserve fork behavior: none. No merge conflicts
  occurred.
- Features explicitly retired: none.
- The `headplane` gitlink remained `7d6616b9d6fbfb76846d5cc832c7ccb306695c8f`.
- Validation: preservation audit PASS; `git diff --check` PASS;
  `pnpm run check:fork` PASS; `go build ./cmd/headscale` PASS;
  `go test ./hscontrol/policy/v2`, `./hscontrol/config`, and
  `./hscontrol/state` PASS. The `cmd/headscale/cli` package retains the
  pre-existing `TestCommandLinesInTheTree` documentation drift that reproduces
  on pre-merge commit `87830019b`.
- Follow-up work: none for fork feature preservation.

Notes for the 2026-11-23 `160d8d2e` merge:

- Upstream changes accepted: policy email-domain resolution from current users,
  live access revocation when a user's email changes, and the associated
  policy/state/servertest coverage.
- Upstream changes rejected to preserve fork behavior: none. The only conflict
  was the import block in `hscontrol/servertest/policy_test.go`; the fork module
  path was retained and upstream's new `types` import was added.
- Features explicitly retired: none.
- The `headplane` gitlink remained `7d6616b9d6fbfb76846d5cc832c7ccb306695c8f`.
- Validation: preservation audit PASS; `go build ./cmd/headscale` PASS;
  `go test ./hscontrol/policy/v2` PASS; `go test ./hscontrol/state` PASS;
  focused `hscontrol/servertest` PASS.
- Follow-up work: none for the merge itself.

Notes for the 2026-11-23 merge:

- Upstream changes accepted: config loader and generated options, auth-cache
  admission and tagged-PAK re-registration, policy group pre-resolution,
  deleted-node 404 behavior, new migrations, and dependency updates.
- Upstream changes rejected to preserve fork behavior: DockerHub login in the
  main container workflow, replacement of the Headplane gitlink, and removal of
  the deprecated `headplane` config key.
- Features explicitly retired: none. The three deleted files above were already
  removed by the fork before this merge; upstream's modified versions were not
  restored.
- Follow-up work: environment-only test limitations remain (`TestTailSQLAccess`,
  `TestAPIv2` missing `tscli`/`tofu`, and the upstream servertest timeout).
- `FP-017` was added after release `v1.1.6` in commit `7aa662f2` when deployment
  configs using the legacy key locations were found to be rejected by the new
  strict config loader. No feature was retired.

Notes for the 2026-11-27 `d9bf885c` merge (configuration overhaul):

- Upstream changes accepted: generated configuration and reference
  (`headscale generate config`, `docs/ref/config-example.yaml`), the strict key
  and value validation, `headscale check config`/`check all` replacing
  `configtest`, `file:` secrets, JSON/HuJSON configuration, the NixOS options
  built on the generated options, and the DNS-01 challenge provider docs.
- Upstream changes rejected to preserve fork behavior: none of substance. The
  fork's example-configuration links to root `config-example.yaml` were dropped
  because upstream removed that file; the fork's `Headplane Configuration`
  section (`FP-006`) was preserved.
- Features explicitly retired: none.
- No `FP-*` path, symbol, or migration was deleted by this merge.
- The `headplane` gitlink was not changed by this merge.
- Merge commit: this commit (`Merge upstream/main into dev`, 2026-11-27). A commit
  cannot record its own SHA; find it with `git log --merges -1`.
- Validation: preservation audit PASS; `git diff --check` PASS;
  `go build ./cmd/headscale` PASS; `go test ./hscontrol/config` PASS; the
  `headscale generate config` output matches `docs/ref/config-example.yaml`
  apart from the generated header, so the mkdocs include is valid.
- Follow-up work: `docs/troubleshooting.md` still names the removed
  `headscale configtest` command, and the Headplane password docs still place
  `headplane.password` in Headscale's configuration file, where the strict
  loader only accepts `headplane.*` for rollback compatibility (`FP-006`).

Notes for the 2026-11-28 `00822e63` merge:

- Upstream changes accepted: the changelog restyle, refused-policy
  documentation and enforcement, `user:*@domain` refusal as a group member,
  capability destinations written once, `via` router coverage and exit-node
  rules, the v1 API query/body/status middleware, and the removal of
  `headscale generate config --running`.
- Upstream changes rejected to preserve fork behavior: none. The fork's v1 RBAC
  (admin API key versus scope-limited OAuth token) was re-applied on top of
  upstream's `authMiddleware`, keeping `principalAdminKey`, `principalScopesKey`,
  `requireScope` and the `devices:core` check for machine approval (`FP-005`).
- Features explicitly retired: none. Upstream's deletion of
  `hscontrol/policy/v2/issue_3212_test.go` was accepted: the fork's copy only
  carried module-path rewrites, and the captures now run in the
  `routes_results` golden suite.
- Conflicts resolved: `CHANGELOG.md` (upstream restyle plus the fork's
  `Dockerfile.tailscale-HEAD` entry and fork release section),
  `flakehashes.json` (recomputed with `go run ./cmd/vendorhash update`),
  `gen/client/v1/client.gen.go` (regenerated with `make client`),
  `hscontrol/api/v1/api.go` (upstream middleware plus fork RBAC), and
  `hscontrol/state/auth_cache_test.go` (upstream registration-lock tests plus
  the fork QR-expiry test).
- Merge artifacts repaired: upstream module paths in six test files, unused
  imports left by upstream removals (`generate.go`, `generate_test.go`,
  `apiv1_policy_test.go`, `apiv2_compat_test.go`, `auth_tags_test.go`,
  `node_health.go`), and the stale `--running` line in
  `docs/ref/configuration.md`.
- The `headplane` gitlink was not changed by this merge.
- Validation: preservation audit PASS; `git diff --check` PASS;
  `go build ./...` PASS; `go vet ./...` PASS; `go test ./hscontrol/state`,
  `./hscontrol/config` and `./cmd/headscale/cli` PASS. `TestTailSQLAccess`
  remains the known environment-only failure that also reproduces on clean
  upstream.
- Follow-up work: none for the merge itself.

Notes for the 2026-12-11 `ab0b280f` merge:

- Upstream changes accepted: the complete upstream merge at `ab0b280f`.
- Upstream changes rejected to preserve fork behavior: none. All Go module
  imports and new fork conflict resolutions use `github.com/blackhiden/headscale`.
- Features explicitly retired: none.
- FP-017 was adapted to upstream's `derp.refresh_interval` key while preserving
  the legacy `derp.server.*` aliases.
- Validation: preservation audit PASS; `pnpm run check:fork` PASS;
  `go build ./cmd/headscale` PASS;
  `go test -gcflags='-e' -run '^$' ./...` PASS.
- Follow-up work: after deployment, configs using
  `derp.server.automatically_add_embedded_derp_region` and
  `disable_check_updates` failed startup. Both are now deprecated aliases under
  FP-017 and load with warnings.

Copy this template for the next merge:

```markdown
| YYYY-MM-DD | <upstream-sha> | <merge-sha> | <FP-ids> | <none or list> | <none or restore commits> | PASS/FAIL | <name> |
```

Notes to append below the table:

- Upstream changes accepted:
- Upstream changes rejected to preserve fork behavior:
- Features explicitly retired (requires approval):
- Follow-up work:

## 8. CI gate coverage

`.github/workflows/fork-features.yml` currently checks only four paths:

| Checked path | Feature |
| --- | --- |
| `hscontrol/updatecheck/` | `FP-002` |
| `hscontrol/api/v1/updatecheck.go` | `FP-002` |
| `hscontrol/api/v1/derp.go` | `FP-003` |
| `headplane/app/update-check/` | `FP-002` |

The following are **not** covered by CI and must be checked with section 4:

- `FP-001` module path and build metadata
- `FP-004` webhook migration and dispatcher
- `FP-005` machine approval API
- `FP-006` Headplane schema repair migrations
- `FP-007` OIDC groups
- `FP-009` QR registration
- `FP-010` server info
- `FP-011` readiness
- `FP-013` required documentation
- `FP-014` single-line fixes
- `FP-016` gitlink selection
- `FP-017` legacy config key aliases
- `FP-018` Headplane custom groups/notes (submodule `check:fork` also verifies
  the annotation service, schema/context/action hooks, filters, and marker
  block)
- `FP-022` Headplane policy history, notifications, status page, bulk actions,
  and cleanup (submodule `check:fork` also verifies the services, migrations,
  ACL/machine wiring, and marker block)

Submodule-side features are covered by
`git -C headplane pnpm run check:fork`, which checks local admin files, login
integration, build defines, the QR scanner, and custom groups/notes.

## 9. Known limitations and current discrepancies

- The `headplane` gitlink recorded in `HEAD` is
  `49ff162c8442f10cb14c83210d210c9e9367fd7c` and the checked-out submodule
  worktree matches it. The nested worktree retains the JWT/IAP feature delta;
  do not reset or discard it without an explicit decision about which commit is
  authoritative.
- The submodule has no Doni-authored commits; preservation there means keeping
  the selected gitlink and the features it represents.
- Some docs still describe the superseded multi-user local-auth design and the
  `-arsydoni4326-alt` suffix. Treat this contract and the current code as the
  source of truth until those docs are reconciled.
- `FP-010` and the `hscontrol/qr_api.go` part of `FP-009` were authored by
  Denny Lastpaste, not Doni Arsy.
- The audit in section 4 is intentionally conservative. It detects deletion
  and token loss, not semantic regressions; run the card verification commands.

## 10. Maintenance

Update this contract when:

- a new fork-specific feature is added — assign the next `FP-*` ID and add a
  card;
- an upstream merge removes, renames, or replaces a listed path;
- the `headplane` gitlink changes;
- a documented convention is intentionally retired — record it in `FP-015`
  and the decision log;
- a verification command becomes stale.

If this file itself is lost during a merge, restore it from the backup branch
or from git history before doing anything else. It is the merge contract.

Record every decision in `session.md` and add a user-visible note to
`CHANGELOG.md` when behavior changes.
