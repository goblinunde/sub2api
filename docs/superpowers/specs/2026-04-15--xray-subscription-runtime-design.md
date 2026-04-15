# Xray Subscription Runtime Design

Date: 2026-04-15

## Goal

Add a new `Xray Runtime` subsystem to Sub2API that:

- keeps the existing static proxy feature unchanged
- parses common airport subscription URLs
- supports `vmess`, `vless`, `trojan`, and `ss`
- runs Xray under backend management on Linux first
- exposes local proxy ports that Sub2API can use as outbound proxies
- supports multiple subscriptions, multiple nodes, and multiple active local ports
- avoids conflicts with common local ports, especially `10808` used by v2rayN

This feature is primarily for Sub2API server-side outbound traffic, not for replacing a desktop client UI.

## Non-Goals

- no Windows runtime support in phase 1
- no direct in-process embedding of Xray runtime into the Sub2API main process
- no Clash YAML or sing-box profile import in phase 1
- no support for `tuic`, `hysteria2`, or `wireguard` in phase 1
- no TUN mode
- no system proxy changes

## Core Decision

`pooxy-example/Xray-core-main` will be used as a project-local source/reference for build and config compatibility, but the actual runtime model will be:

- Sub2API backend manages Xray as a child process
- Xray runs as an isolated external process with generated config files
- Sub2API consumes Xray through local proxy endpoints such as `socks5://127.0.0.1:11080`

This provides operational isolation, simpler upgrades, and lower risk than running Xray inside the main Go process.

## High-Level Architecture

There will be two parallel outbound systems:

1. Existing static proxy system
   - current `Proxy` entity
   - current admin pages and account binding
   - current `proxyutil` outbound behavior

2. New Xray Runtime system
   - subscription ingestion
   - node parsing and persistence
   - Xray config generation
   - managed Xray process lifecycle
   - local SOCKS5 proxy endpoints

Sub2API outbound resolution will support both systems without merging their storage models.

## Runtime Model

### Why not direct library embedding

Directly importing `pooxy-example/Xray-core-main` into Sub2API and starting Xray in-process would create tighter coupling in:

- panic and crash surface
- memory and goroutine isolation
- config reload handling
- logging and debugging
- upgrades to Xray source

The better engineering boundary is:

- use the local Xray source tree for controlled builds and reference
- run the compiled `xray` binary as a managed child process

### Runtime layout

Recommended runtime directory layout:

```text
backend/runtime/xray/
  bin/
    xray
  configs/
    instance-<id>.json
  logs/
    instance-<id>.log
  state/
    instance-<id>.pid
```

### Startup and recovery

On backend startup:

- scan persisted Xray instances marked as running
- verify if their process still exists
- mark stale instances as stopped if process is gone
- optionally auto-restart instances marked `auto_start=true`

On backend shutdown:

- stop child processes cleanly
- remove stale PID files

## Data Model

New independent entities are required. Existing `Proxy` remains unchanged.

### `xray_subscriptions`

Purpose: stores airport subscription sources.

Fields:

- `id`
- `name`
- `url`
- `enabled`
- `user_agent`
- `refresh_interval_minutes`
- `last_sync_at`
- `last_sync_status`
- `last_error`
- `created_at`
- `updated_at`

### `xray_nodes`

Purpose: stores parsed nodes from subscriptions.

Fields:

- `id`
- `subscription_id`
- `name`
- `protocol`
- `server`
- `server_port`
- `raw_link`
- `node_hash`
- `enabled`
- `tls_enabled`
- `network`
- `security_mode`
- `metadata_json`
- `created_at`
- `updated_at`

Notes:

- `metadata_json` holds protocol-specific fields
- `node_hash` is used for dedupe across refreshes
- nodes are normalized, not stored as opaque text only

### `xray_instances`

Purpose: stores concrete local runtime instances mapped to one node.

Fields:

- `id`
- `name`
- `node_id`
- `enabled`
- `is_default`
- `listen_host`
- `listen_port`
- `inbound_type`
- `status`
- `pid`
- `config_path`
- `log_path`
- `last_started_at`
- `last_stopped_at`
- `last_error`
- `auto_start`
- `created_at`
- `updated_at`

Phase 1:

- `inbound_type` only supports `socks5`
- `listen_host` defaults to `127.0.0.1`

### Account outbound binding

Do not overload the current `proxy_id` model.

Recommended phase 1 account binding change:

- add nullable `xray_instance_id` to accounts
- keep existing `proxy_id`
- enforce at service level that one account uses at most one outbound override at a time

Resolution priority:

1. `account.proxy_id`
2. `account.xray_instance_id`
3. global default Xray instance
4. direct outbound

### Global default Xray instance

Add a backend setting such as:

- `gateway.default_xray_instance_id`

This allows Sub2API to use one default Xray local port without forcing per-account rebinding everywhere.

## Port Strategy

The subsystem must explicitly avoid common collisions.

Reserved ports:

- `10808` reserved because v2rayN commonly uses it for SOCKS
- `10809` reserved because v2rayN commonly uses it for HTTP
- current backend port, default `8080`
- frontend dev port, default `8990`
- any configured setup or runtime server port

Recommended Xray local port pools:

- SOCKS5: `11080-11179`
- optional future HTTP: `11280-11379`

Rules:

- never auto-assign `10808` or `10809`
- scan candidate ports in the configured pool
- skip already bound ports
- persist the assigned port in `xray_instances`
- allow explicit custom ports if not reserved and not occupied

Phase 1 default:

- first created active instance gets `127.0.0.1:11080`

## Subscription Parsing

### Supported subscription source

Phase 1 supports standard HTTP/HTTPS subscription URLs returning:

- base64-encoded node list
- plain text node list

### Supported node protocols

- `vmess://`
- `vless://`
- `trojan://`
- `ss://`

### Parsing pipeline

1. fetch subscription content
2. trim and inspect content
3. if base64, decode
4. split by lines
5. parse each line by scheme
6. normalize protocol-specific fields
7. compute deterministic `node_hash`
8. upsert nodes for that subscription
9. disable or soft-remove nodes absent in the latest refresh

### Source/reference usage

`pooxy-example/v2rayN-master` can be used as parsing and config reference for edge cases, but Sub2API should implement its own Go parser for the supported subset rather than introducing a .NET dependency.

`pooxy-example/Xray-core-main` can be used to verify config compatibility and to produce the managed binary, but runtime control remains process-based.

## Xray Config Generation

Each active instance generates a dedicated Xray JSON config.

Phase 1 config shape:

- one local inbound
  - type: SOCKS5
  - host: `127.0.0.1`
  - port: allocated local port
- one outbound
  - derived from selected node
- minimal routing
  - direct all traffic through the selected outbound
- logging
  - file output per instance

The generated config should be deterministic and fully owned by Sub2API.

No user-edited custom config support in phase 1.

## Process Management

Backend responsibilities:

- start Xray
- stop Xray
- restart Xray
- detect exit
- capture logs
- update instance state

Implementation model:

- use `os/exec`
- start `xray -config <generated-config>`
- persist child PID
- redirect stdout/stderr to per-instance log file
- monitor exit asynchronously

State model:

- `stopped`
- `starting`
- `running`
- `error`
- `stopping`

## Integration with Existing Outbound Flow

Sub2API already knows how to use proxy URLs in outbound HTTP transports.

Phase 1 integration should reuse that path:

- an active Xray instance exposes a standard proxy URL
- recommended form: `socks5://127.0.0.1:<listen_port>`
- where remote DNS behavior matters, we should expose `socks5h://127.0.0.1:<listen_port>` semantics at the service layer

This means most existing outbound call sites can remain unchanged after outbound resolution chooses an Xray instance.

## Admin API Surface

New admin groups:

- `/api/v1/admin/xray/subscriptions`
- `/api/v1/admin/xray/nodes`
- `/api/v1/admin/xray/instances`

Phase 1 operations:

### Subscriptions

- list subscriptions
- create subscription
- update subscription
- delete subscription
- sync subscription now

### Nodes

- list nodes by subscription
- enable/disable node
- inspect normalized node details

### Instances

- list instances
- create instance from node
- update instance
- delete instance
- start instance
- stop instance
- restart instance
- set default instance
- test instance connectivity

## Admin UI

Add a new top-level admin module instead of overloading the current proxy page.

Recommended sections:

1. Subscription list
   - add subscription
   - refresh now
   - see last sync state

2. Node list
   - filter by subscription
   - show protocol, host, port, and normalized name
   - create runtime instance from node

3. Runtime instance list
   - show local port
   - show running state
   - start/stop/restart
   - mark as default
   - copy local proxy URL

Account form changes:

- keep existing static proxy selector
- add Xray instance selector
- show that static proxy and Xray instance are mutually exclusive

## Security and Operational Constraints

- bind local inbounds only to `127.0.0.1`
- never expose Xray local socks port on `0.0.0.0` by default
- sanitize subscription URL logs
- redact secrets in node metadata where needed
- ensure generated config files are not world-writable
- ensure child process cleanup on restart and crash recovery

## Linux-First Scope

Phase 1 assumes Linux development and deployment.

Requirements:

- local executable permission handling for the managed Xray binary
- predictable file locations under project/runtime directory
- no desktop client assumptions

Windows support can be added later after the Linux workflow is stable.

## Build Strategy

Use `pooxy-example/Xray-core-main` as a vendored build/reference source.

Recommended workflow:

- add a project script or Make target to build/copy the managed `xray` binary into `backend/runtime/xray/bin/xray`
- do not compile Xray during normal backend unit tests
- runtime should fail gracefully if managed binary is missing

## Testing Strategy

### Unit tests

- parse `vmess`, `vless`, `trojan`, `ss`
- base64 subscription decoding
- node dedupe and upsert
- port allocator conflict skipping
- config generation snapshots
- outbound resolver precedence

### Integration tests

- sync a mock subscription HTTP server
- create an instance from a parsed node
- generate config
- start a stubbed or real Xray process in Linux test environment where feasible
- verify the instance publishes the expected local port state

### Runtime verification

Manual Linux verification:

- import a real subscription
- create an instance
- start it on `11080`
- configure one Sub2API account or global default to use it
- verify upstream requests travel through the selected node

## Rollout Plan

### Phase 1

- schema and persistence
- subscription parsing
- Xray config generation
- managed child process lifecycle
- Linux local runtime
- one default active instance
- multiple instances supported
- account and global binding

### Phase 2

- richer runtime health details
- subscription auto-refresh scheduler
- node testing and ranking
- better log surfacing in admin UI

### Phase 3

- optional HTTP local inbound
- Windows support
- advanced node selection policy

## Risks

- subscription formats vary and contain edge cases
- some providers emit malformed or nonstandard node links
- process lifecycle bugs can leave stale ports or stale DB state
- account binding can become confusing if static proxy and Xray instance are both present

## Mitigations

- keep supported protocol set small in phase 1
- normalize and validate strictly
- isolate runtime state in a dedicated subsystem
- reserve and scan a fixed port pool
- use mutually exclusive binding rules in admin and service validation

## Decision Summary

The recommended implementation is:

- independent `Xray Runtime` subsystem
- no changes to the semantics of the existing static `Proxy` system
- `Xray-core-main` used as vendored build/reference source
- Xray executed as managed child processes
- Linux-first
- SOCKS5 local outbound only in phase 1
- account-level and global default integration into existing Sub2API outbound flow
