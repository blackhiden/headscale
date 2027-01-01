# Specification

This document describes the functional and non-functional requirements for the
`arsydoni4326-alt` fork of Headscale and its frontend, Headplane. It is the
reference for what the project must do, its constraints, and the acceptance
criteria used to evaluate changes.

> For how the system is structured internally, see
> [Architecture](./ARCHITECTURE.md). For the high-level direction, see
> [Roadmap](./ROADMAP.md). For past changes, see [Changelog](./CHANGELOG.md).
> Headplane's own specification and architecture live in
> [`headplane/docs/`](./headplane/docs/).

## Product Overview

Headscale is an open source, self-hosted implementation of the Tailscale
control server. It manages node registration, IP allocation, policy
enforcement, and DERP routing for self-hosted tailnets. Headplane is a
self-hosted web UI for Headscale.

This fork tracks upstream Headscale closely while adding a small set of
fork-specific features, most notably the update checker that spans both the Go
backend (`hscontrol/updatecheck/`) and the Headplane frontend
(`headplane/app/update-check/`).

## Feature Preservation

All existing features and customizations in this repository are load-bearing
and must be preserved. This includes, but is not limited to:

- The `-arsydoni4326-alt` version suffix convention (tags, changelog entries,
  package versions).
- The update-check feature: `hscontrol/updatecheck/` (backend) and
  `headplane/app/update-check/` (frontend). Both are marked "DO NOT REMOVE" and
  must survive upstream merges.
- The `GET /api/v1/update-check` endpoint and its no-auth behavior.
- The Dockerfile build args (`APP_VERSION`, `APP_COMMIT`, `BUILD_DATE`) and the
  `__COMMIT_HASH__` Vite global.
- The fork repository targets (`github.com/blackhiden/headscale` and
  `github.com/arsydoni4326-alt/headplane`).

Every change must be **additive and non-destructive**. No change may remove,
rename, or break an existing feature without explicit review and a documented
migration path.

## Functional Requirements

### FR-1: Update check

- **FR-1.1**: `GET /api/v1/update-check` returns the running binary's version
  information (version, commit, build time, dirty flag).
- **FR-1.2**: With `?check=true`, the endpoint fetches the latest release tag
  from the remote GitHub repository and compares it with the running binary's
  version using semver precedence. For dev builds (dirty, pseudo-version, or
  untagged), it falls back to comparing short commit hashes.
- **FR-1.3**: The endpoint is intentionally unauthenticated.
- **FR-1.4**: Results are cached server-side for 15 minutes to stay within
  GitHub's unauthenticated rate limits (60 req/hour).
- **FR-1.5**: The remote repository is configurable via the
  `HEADSCALE_UPDATE_CHECK_REPO` environment variable (format: `owner/repo`),
  defaulting to `arsydoni4326-alt/headscale`.
- **FR-1.6**: The Headplane frontend checks for updates on page load and shows
  a modal when a new version is available. Results are cached in
  `sessionStorage` for 15 minutes. The modal includes "Dismiss for this
  session" and "Remind me later (24h)" options.
- **FR-1.7**: Prometheus metrics are exposed for the endpoint:
  `headscale_updatecheck_requests_total`,
  `headscale_updatecheck_remote_failures_total`,
  `headscale_updatecheck_cache_hits_total`,
  `headscale_updatecheck_cache_misses_total`.

### FR-2: Versioning

- **FR-2.1**: All version numbers end with the suffix `-arsydoni4326-alt`.

### FR-3: Audit log

- **FR-3.1**: Headplane records an audit trail of changes made through its UI:
  machine operations (register, rename, expire, delete, tags, routes,
  reassign), ACL policy updates, DNS setting changes, pre-auth key creation
  and expiry, and user management actions.
- **FR-3.2**: Each entry records the actor (user or API key), the action, the
  affected resource, a JSON details payload, and a timestamp.
- **FR-3.3**: The audit log is viewable in the Headplane UI at `/audit`, with
  filters by action and actor, and pagination.
- **FR-3.4**: Actions performed directly against the Headscale API or CLI are
  not recorded (Headscale has no audit API); this is a documented limitation.

### FR-4: DERP status

- **FR-4.1**: `GET /api/v1/derp` returns the current DERP relay map
  configuration: whether DERP is configured, the total region count, and each
  region's ID, name, code, and nodes (name, hostname, DERP/STUN ports, IPv4,
  IPv6).
- **FR-4.2**: The Headplane UI shows a DERP status page at `/derp` with summary
  cards and per-region node details.
- **FR-4.3**: When the server does not expose the DERP endpoint (older
  version), the page degrades gracefully with a compatibility notice.

### FR-5: Network topology visualization

- **FR-5.1**: The Headplane UI shows a visual topology of the tailnet at
  `/topology`, grouping nodes by owner and highlighting subnet routers, exit
  nodes, online/offline state, and expiry.
- **FR-5.2**: The topology supports pan/zoom, hover tooltips, click-through to
  machine details, and filters by owner and online state.

### FR-6: Bulk machine operations

- **FR-6.1**: Machines can be multi-selected in the Headplane machines page and
  expired, deleted, or re-tagged in bulk.
- **FR-6.2**: Bulk actions require write permission on every selected machine
  and record a single audit entry per action.

### FR-7: Export/import

- **FR-7.1**: The ACL policy can be exported as a HuJSON file and imported from
  a file into the editor.
- **FR-7.2**: The Headscale configuration can be exported as YAML or as a JSON
  bundle, and a previously exported bundle can be uploaded for import.

### FR-8: Version compatibility tracking

- **FR-8.1**: Headplane maintains a registry of features and the minimum
  Headscale version each requires.
- **FR-8.2**: The settings page shows the connected Headscale version and lists
  features unavailable on that version.
- **FR-8.3**: Pages that depend on newer endpoints (e.g. DERP status) show a
  compatibility notice instead of failing when the server is too old.

### FR-9: Pending registration approval

- **FR-9.1**: `GET /api/v1/auth/pending` lists interactive node registrations
  waiting for an administrator's decision, returning the auth ID, hostname, OS,
  requested tags, machine key, node key, and expiry. The endpoint requires an
  admin API key or the `devices:core` OAuth scope.
- **FR-9.2**: Headplane polls the endpoint through its live store and pushes
  changes over the existing `/events/live` SSE stream.
- **FR-9.3**: Administrators with `write_machines` see a popup with the pending
  registration details, choose a Headscale user, and accept or reject it. Accept
  calls `POST /api/v1/auth/register`; reject calls `POST /api/v1/auth/reject`.
- **FR-9.4**: Both decisions are recorded in the Headplane audit log
  (`machine.register` / `machine.reject`).
- **FR-9.5**: On Headscale versions without the endpoint, Headplane treats the
  pending list as empty and hides the popup.

### FR-10: Pending route approval

- **FR-10.1**: `GET /api/v1/node/routes/pending` lists routes announced by nodes
  that are not approved, returning the node ID, node name, given name, user ID,
  user name, route, and whether it is an exit route. The endpoint requires an
  admin API key or the `devices:core` OAuth scope.
- **FR-10.2**: Headplane polls the endpoint through its live store and pushes
  changes over the existing `/events/live` SSE stream.
- **FR-10.3**: Administrators with `write_machines` see a popup with the route,
  machine, and owner details, and accept or reject it. Accept calls
  `POST /api/v1/node/{id}/approve_routes`; reject records the route in
  Headplane's `rejected_routes` table so it is not offered again.
- **FR-10.4**: Both decisions are recorded in the Headplane audit log
  (`machine.routes` / `machine.route_reject`).
- **FR-10.5**: On Headscale versions without the endpoint, Headplane treats the
  pending list as empty and hides the popup.

### FR-11: Machine attention, inventory export, and diagnostics

- **FR-11.1**: The Headplane Machines page flags machines that need attention
  from the Headscale v0 node API (`problems`, `updateAvailable`, `expired`,
  `approved`, `expiry`): badges for a needed Tailscale update, an expiring key,
  an unapproved device, or a failing health check, an Attention filter, and a
  summary card with counts.
- **FR-11.2**: The Machines page shows a software overview with counts by
  Tailscale version and operating system, and how many machines are behind the
  latest Tailscale version.
- **FR-11.3**: The Machines page exports the filtered machine list as CSV or
  JSON with the owner, addresses, OS, version, tags, routes, custom groups,
  note, and last seen time.
- **FR-11.4**: Each machine page can copy a non-secret diagnostic summary
  containing the version, OS, key expiry, routes, problems, and endpoints. Keys
  are never included.

### FR-12: Policy history, notifications, status page, bulk actions, and cleanup

- **FR-12.1**: Every saved ACL policy version is stored in Headplane's SQLite
  database (`policy_history`) with a timestamp and optional note. The ACL
  History tab lists versions, compares a version with the current policy, and
  restores a previous version; a restore is recorded as a new history entry.
- **FR-12.2**: The ACL Cleanup tab reports machines using undeclared tags, tags
  with no owner, unused groups, and machines with no expiry, with links to the
  machine pages and the Tags & Groups editor.
- **FR-12.3**: Optional `notifications` send a message when a pending
  registration or route appears and, with `reminders: true`, when nodes are
  expiring soon or need a Tailscale update. Messages support a generic JSON
  webhook, ntfy, and Discord; each item or node state is sent once and tracked
  in `notification_state`.
- **FR-12.4**: Optional `status_page` serves a read-only `/status/<token>` page
  without a session, returning 404 for a missing or wrong token. It shows only
  aggregate data: node and online counts, expired and expiring-soon counts,
  Headscale version and health, and DERP region and relay counts.
- **FR-12.5**: The Machines bulk selection can approve unapproved machines and
  approve every advertised subnet and exit route on the selected machines,
  alongside bulk expire, delete, and tag actions.

### FR-13: Lifecycle webhooks

- **FR-13.1**: Webhooks can subscribe to node lifecycle events
  (`node_registered`, `node_approved`, `node_expired`, `node_deleted`), route
  lifecycle events (`route_pending`, `route_approved`), and `user_disabled`, in
  addition to the existing `node_up`, `node_down`, `health_check_fail`, and
  `alert_firing` events.
- **FR-13.2**: Delivery is asynchronous and retries transient failures (network
  errors, `429`, and `5xx`) up to three times with exponential backoff.
- **FR-13.3**: Node events carry `node_id`, `node_name`, and `user_name`; route
  events add `route` and `is_exit`; user events carry `user_id` and
  `user_name`.

### FR-14: v1 node compatibility fields

- **FR-14.1**: The deprecated v1 node response includes `clientVersion`, `os`,
  and `problems`, matching the v0 node fields, while v1 remains supported.

## Non-Functional Requirements

### NFR-1: Compatibility

- The fork tracks upstream Headscale closely; upstream features must keep
  working.
- No breaking changes to configuration, behavior, or API without an explicit
  migration path and prior discussion.

### NFR-2: Testing

- Backend changes require unit tests and, when practical, integration tests.
- Frontend changes require unit tests and a clean typecheck.
- Fork-specific features are protected by a CI check that fails if they are
  removed.

### NFR-3: Documentation

- Features are only complete when their documentation is complete.
- The user-facing docs site (`docs/`) must reflect fork-specific features.

## Constraints

- **Stack**: Go for the backend; React Router 7 + Vite + TypeScript for the
  Headplane frontend.
- **Versioning**: semantic versioning with the `-arsydoni4326-alt` suffix.
- **Database**: SQLite for local development, PostgreSQL for
  integration-heavy tests.

## Acceptance Criteria

A change is considered complete when:

1. It implements the smallest correct change for the requirement and does not
   alter unrelated behavior.
2. Tests exist and pass.
3. The documentation reflects the new behavior.
4. No breaking change to configuration or API exists without a documented
   migration path.
