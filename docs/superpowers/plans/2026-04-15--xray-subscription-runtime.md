# Xray Subscription Runtime Implementation Plan

Date: 2026-04-15

## Scope

Implement a Linux-first Xray subscription runtime subsystem that:

- preserves the current static proxy system
- adds subscription parsing for `vmess`, `vless`, `trojan`, `ss`
- manages Xray child processes through the backend
- provides local SOCKS5 ports for Sub2API outbound traffic
- supports multiple subscriptions, multiple nodes, multiple instances
- supports one global default Xray instance plus per-account override

## File Responsibilities

### New backend schema and repository layer

- `backend/ent/schema/xray_subscription.go`
- `backend/ent/schema/xray_node.go`
- `backend/ent/schema/xray_instance.go`
- `backend/internal/repository/xray_subscription_repo.go`
- `backend/internal/repository/xray_node_repo.go`
- `backend/internal/repository/xray_instance_repo.go`

### New service layer

- `backend/internal/service/xray_subscription.go`
- `backend/internal/service/xray_instance.go`
- `backend/internal/service/xray_runtime_service.go`
- `backend/internal/service/xray_parser.go`
- `backend/internal/service/xray_config_generator.go`
- `backend/internal/service/xray_port_allocator.go`

### New handlers and routes

- `backend/internal/handler/admin/xray_handler.go`
- `backend/internal/server/routes/admin.go`
- `backend/internal/handler/wire.go`
- `backend/cmd/server/wire.go`
- `backend/cmd/server/wire_gen.go`

### Existing model integration

- `backend/ent/schema/account.go`
- `backend/internal/service/account.go`
- `backend/internal/service/account_service.go`
- `backend/internal/service/gateway_service.go`
- `backend/internal/service/openai_gateway_service.go`
- `backend/internal/service/admin_service.go`

### Settings integration

- `backend/internal/service/domain_constants.go`
- `backend/internal/service/setting_service.go`
- `backend/internal/config/config.go`

### Frontend

- `frontend/src/router/index.ts`
- `frontend/src/api/admin/xray.ts`
- `frontend/src/views/admin/XraySubscriptionsView.vue`
- `frontend/src/views/admin/XrayNodesView.vue`
- `frontend/src/views/admin/XrayInstancesView.vue`
- `frontend/src/components/common/XrayInstanceSelector.vue`
- `frontend/src/views/admin/AccountsView.vue`
- `frontend/src/types/index.ts`
- `frontend/src/i18n/locales/zh.ts`
- `frontend/src/i18n/locales/en.ts`

### Runtime/build helpers

- `backend/Makefile`
- `Makefile`
- `scripts/build-xray-runtime.sh`

### Tests

- `backend/internal/service/xray_parser_test.go`
- `backend/internal/service/xray_config_generator_test.go`
- `backend/internal/service/xray_port_allocator_test.go`
- `backend/internal/service/xray_runtime_service_test.go`
- `backend/internal/handler/admin/xray_handler_test.go`
- `frontend/src/views/admin/__tests__/XrayInstancesView.spec.ts`

## Implementation Order

### Task 1: Add Ent schemas and account binding fields

- Files to modify:
  - `backend/ent/schema/xray_subscription.go`
  - `backend/ent/schema/xray_node.go`
  - `backend/ent/schema/xray_instance.go`
  - `backend/ent/schema/account.go`
- Failing test step:
  - add schema-level and repository smoke tests that reference the new entities and `account.xray_instance_id`
- Verify failure:
  - run the relevant Go tests and confirm build fails before schema exists
- Minimal implementation:
  - define the three new entities
  - add `xray_instance_id` nullable field to account
  - add indexes and edges
- Verify pass:
  - regenerate Ent code and rerun schema-level tests
- Commit step:
  - `git add ... && git commit -m "feat: add xray runtime data model"`

### Task 2: Build repositories for subscriptions, nodes, and instances

- Files to modify:
  - `backend/internal/repository/xray_subscription_repo.go`
  - `backend/internal/repository/xray_node_repo.go`
  - `backend/internal/repository/xray_instance_repo.go`
- Failing test step:
  - add repository tests for create, list, upsert-like refresh behavior, and state updates
- Verify failure:
  - run repository tests and confirm missing repository methods fail
- Minimal implementation:
  - implement CRUD methods
  - implement node replacement/update for a subscription refresh
  - implement instance state update helpers
- Verify pass:
  - rerun repository tests
- Commit step:
  - `git add ... && git commit -m "feat: add xray runtime repositories"`

### Task 3: Implement the subscription parser

- Files to modify:
  - `backend/internal/service/xray_parser.go`
  - `backend/internal/service/xray_parser_test.go`
- Failing test step:
  - add table-driven tests for `vmess`, `vless`, `trojan`, `ss`
  - add tests for base64 subscription blobs and mixed line lists
- Verify failure:
  - run parser tests and confirm unsupported parser stubs fail
- Minimal implementation:
  - implement fetch-independent parsing from raw subscription text
  - normalize parsed nodes into service structs
  - compute stable node hash
- Verify pass:
  - rerun parser tests
- Commit step:
  - `git add ... && git commit -m "feat: add xray subscription parser"`

### Task 4: Implement port allocation policy

- Files to modify:
  - `backend/internal/service/xray_port_allocator.go`
  - `backend/internal/service/xray_port_allocator_test.go`
- Failing test step:
  - add tests that reserve `10808`, `10809`, `8080`, `8990`
  - add tests that skip occupied ports and choose next free port in `11080-11179`
- Verify failure:
  - run allocator tests and confirm missing allocator fails
- Minimal implementation:
  - create a deterministic allocator with reserved-port and runtime-port checks
  - make pool configurable but default to `11080-11179`
- Verify pass:
  - rerun allocator tests
- Commit step:
  - `git add ... && git commit -m "feat: add xray port allocator"`

### Task 5: Implement Xray config generation

- Files to modify:
  - `backend/internal/service/xray_config_generator.go`
  - `backend/internal/service/xray_config_generator_test.go`
- Failing test step:
  - add snapshot-like tests for generated configs from each supported protocol
- Verify failure:
  - run generator tests and confirm config content does not exist yet
- Minimal implementation:
  - generate minimal Xray JSON for one local SOCKS5 inbound and one outbound node
  - write generated config to runtime directory
- Verify pass:
  - rerun generator tests
- Commit step:
  - `git add ... && git commit -m "feat: add xray config generator"`

### Task 6: Implement managed runtime process service

- Files to modify:
  - `backend/internal/service/xray_runtime_service.go`
  - `backend/internal/service/xray_runtime_service_test.go`
  - `scripts/build-xray-runtime.sh`
  - `backend/Makefile`
  - `Makefile`
- Failing test step:
  - add tests for start, stop, stale pid cleanup, missing binary, and state transitions using a stub executable
- Verify failure:
  - run runtime tests and confirm process manager is absent
- Minimal implementation:
  - manage runtime directories
  - start child process with generated config
  - capture PID and logs
  - stop child process cleanly
  - mark state transitions in persistence
- Verify pass:
  - rerun runtime tests
- Commit step:
  - `git add ... && git commit -m "feat: add managed xray runtime service"`

### Task 7: Implement subscription sync service

- Files to modify:
  - `backend/internal/service/xray_subscription.go`
  - `backend/internal/service/xray_instance.go`
- Failing test step:
  - add tests for downloading a mock subscription, parsing, deduping, and refreshing node set
- Verify failure:
  - run service tests and confirm sync workflow is missing
- Minimal implementation:
  - download subscription content
  - parse nodes
  - upsert nodes per subscription
  - track sync status and last error
- Verify pass:
  - rerun service tests
- Commit step:
  - `git add ... && git commit -m "feat: add xray subscription sync workflow"`

### Task 8: Integrate outbound resolution with account and global default settings

- Files to modify:
  - `backend/internal/service/account.go`
  - `backend/internal/service/account_service.go`
  - `backend/internal/service/gateway_service.go`
  - `backend/internal/service/openai_gateway_service.go`
  - `backend/internal/service/setting_service.go`
  - `backend/internal/service/domain_constants.go`
- Failing test step:
  - add tests for outbound precedence:
    - static proxy override
    - account Xray instance override
    - global default Xray instance
    - direct fallback
- Verify failure:
  - run service tests and confirm current resolver ignores Xray instance
- Minimal implementation:
  - resolve active Xray instance into a standard local proxy URL
  - enforce mutual exclusion between `proxy_id` and `xray_instance_id`
  - support a global default instance setting
- Verify pass:
  - rerun service tests
- Commit step:
  - `git add ... && git commit -m "feat: wire xray instances into outbound resolution"`

### Task 9: Add admin service methods and HTTP handlers

- Files to modify:
  - `backend/internal/service/admin_service.go`
  - `backend/internal/handler/admin/xray_handler.go`
  - `backend/internal/server/routes/admin.go`
  - `backend/internal/handler/admin/xray_handler_test.go`
  - `backend/internal/handler/wire.go`
  - `backend/cmd/server/wire.go`
  - `backend/cmd/server/wire_gen.go`
- Failing test step:
  - add handler tests for subscription CRUD, sync-now, node listing, instance CRUD, start, stop, restart, set-default
- Verify failure:
  - run handler tests and confirm routes are missing
- Minimal implementation:
  - expose the required admin endpoints
  - map request DTOs to service methods
- Verify pass:
  - rerun handler tests
- Commit step:
  - `git add ... && git commit -m "feat: add admin xray runtime APIs"`

### Task 10: Add frontend admin APIs and types

- Files to modify:
  - `frontend/src/api/admin/xray.ts`
  - `frontend/src/types/index.ts`
  - `frontend/src/i18n/locales/zh.ts`
  - `frontend/src/i18n/locales/en.ts`
- Failing test step:
  - add or update frontend type-based tests for API response shape and selectors
- Verify failure:
  - run frontend tests and typecheck to confirm missing module/types
- Minimal implementation:
  - add API client methods
  - add typed models for subscriptions, nodes, instances
  - add i18n keys
- Verify pass:
  - rerun frontend tests and typecheck
- Commit step:
  - `git add ... && git commit -m "feat: add frontend xray runtime client layer"`

### Task 11: Add admin pages for subscriptions, nodes, and instances

- Files to modify:
  - `frontend/src/router/index.ts`
  - `frontend/src/views/admin/XraySubscriptionsView.vue`
  - `frontend/src/views/admin/XrayNodesView.vue`
  - `frontend/src/views/admin/XrayInstancesView.vue`
  - `frontend/src/views/admin/__tests__/XrayInstancesView.spec.ts`
- Failing test step:
  - add component tests for list rendering, start/stop actions, and default instance toggle
- Verify failure:
  - run frontend tests and confirm pages do not exist
- Minimal implementation:
  - add admin pages
  - include sync-now, create-instance, start/stop, default marker, and copy local socks URL actions
- Verify pass:
  - rerun frontend tests and typecheck
- Commit step:
  - `git add ... && git commit -m "feat: add admin xray runtime pages"`

### Task 12: Add account-side Xray instance selection

- Files to modify:
  - `frontend/src/components/common/XrayInstanceSelector.vue`
  - `frontend/src/views/admin/AccountsView.vue`
- Failing test step:
  - add tests that account form enforces one of static proxy or Xray instance
- Verify failure:
  - run frontend tests and confirm selector integration is absent
- Minimal implementation:
  - add instance selector to account edit UI
  - disable conflicting field when the other is chosen
- Verify pass:
  - rerun frontend tests
- Commit step:
  - `git add ... && git commit -m "feat: add account xray instance binding UI"`

### Task 13: Add startup reconciliation for runtime instances

- Files to modify:
  - `backend/cmd/server/wire.go`
  - `backend/cmd/server/wire_gen.go`
  - `backend/internal/service/xray_runtime_service.go`
- Failing test step:
  - add service tests for stale instance cleanup on startup
- Verify failure:
  - run service tests and confirm no reconciliation path exists
- Minimal implementation:
  - reconcile DB state with PID files and actual processes during startup
  - optionally auto-restart `auto_start=true` instances
- Verify pass:
  - rerun service tests
- Commit step:
  - `git add ... && git commit -m "feat: reconcile xray runtime state on startup"`

## Commands

Backend test commands:

```bash
cd backend
go test ./internal/service/...
go test ./internal/handler/admin/...
go test ./internal/repository/...
```

Frontend test commands:

```bash
cd frontend
pnpm test
pnpm typecheck
```

Ent regeneration command:

```bash
cd backend
go generate ./ent
```

Managed runtime build command:

```bash
./scripts/build-xray-runtime.sh
```

## Expected Verification Outcomes

- subscriptions can be synced from HTTP/HTTPS URLs
- supported nodes are parsed and normalized
- local SOCKS5 ports are allocated from the safe range and skip `10808`
- Xray child process can be started and stopped cleanly
- Sub2API can resolve either static proxy or Xray runtime proxy without confusion
- one default Xray instance can be used globally while multiple instances remain available

## Self-Review Checklist

- every task names exact files
- every task contains fail-first and pass-later verification
- no placeholder steps remain
- runtime model is process-managed, not in-process embedded
- existing static proxy functionality remains untouched by storage design

## Execution Recommendation

Recommended next mode: execute inline in small vertical slices, starting with:

1. schemas and repositories
2. parser and config generation
3. runtime process management
4. outbound integration
5. admin UI
