#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
STATE_DIR="$ROOT_DIR/.dev-run"
LOG_DIR="$STATE_DIR/logs"

COMMAND="${1:-start}"
if [[ $# -gt 0 ]]; then
  shift
fi

CONFIG_FILE="${CONFIG_FILE:-$ROOT_DIR/backend/config.yaml}"
FRONTEND_HOST="${FRONTEND_HOST:-127.0.0.1}"
FRONTEND_PORT="${FRONTEND_PORT:-8990}"
WAIT_TIMEOUT_SECONDS="${WAIT_TIMEOUT_SECONDS:-60}"
DB_PROBE_DB="${DB_PROBE_DB:-postgres}"
CREATE_DB_IF_MISSING="${CREATE_DB_IF_MISSING:-0}"
AUTO_INSTALL_FRONTEND_DEPS="${AUTO_INSTALL_FRONTEND_DEPS:-1}"
WITH_XRAY="auto"
DRY_RUN=0
XRAY_BIN="${XRAY_BIN:-}"
XRAY_CONFIG_FILE="${XRAY_CONFIG_FILE:-}"
XRAY_WORKDIR="${XRAY_WORKDIR:-$ROOT_DIR}"
XRAY_ZIP_FILE="${XRAY_ZIP_FILE:-$ROOT_DIR/pooxy-example/Xray-linux-64.zip}"

BACKEND_HOST=""
BACKEND_PORT=""
BACKEND_HEALTH_HOST=""
DB_HOST=""
DB_PORT=""
DB_USER=""
DB_PASSWORD=""
DB_NAME=""
DB_SSLMODE=""
REDIS_HOST=""
REDIS_PORT=""
REDIS_PASSWORD=""
REDIS_DB=""
REDIS_ENABLE_TLS=""

usage() {
  cat <<'EOF'
Usage:
  scripts/dev-stack.sh <command> [options]

Commands:
  check    Validate toolchain, config, PostgreSQL, Redis, and optional Xray inputs
  start    Run checks, then start optional Xray, backend, and frontend
  stop     Stop processes started by this script
  restart  Stop then start
  status   Show process and log status
  test     Run smoke tests against the current stack

Options:
  --config PATH         Config file to read, default: backend/config.yaml
  --with-xray           Require Xray and include it in checks/startup
  --without-xray        Skip Xray entirely
  --xray-bin PATH       Xray binary path, default: first xray in PATH
  --xray-config PATH    Xray config JSON path
  --frontend-host HOST  Frontend dev server host, default: 127.0.0.1
  --frontend-port PORT  Frontend dev server port, default: 8990
  --dry-run             Print start/stop actions without executing them
  --help                Show this message

Useful environment overrides:
  DATABASE_HOST DATABASE_PORT DATABASE_USER DATABASE_PASSWORD DATABASE_DBNAME DATABASE_SSLMODE
  REDIS_HOST REDIS_PORT REDIS_PASSWORD REDIS_DB REDIS_ENABLE_TLS
  SERVER_HOST SERVER_PORT
  WAIT_TIMEOUT_SECONDS CREATE_DB_IF_MISSING AUTO_INSTALL_FRONTEND_DEPS XRAY_ZIP_FILE
EOF
}

log() {
  printf '[dev-stack] %s\n' "$*"
}

warn() {
  printf '[dev-stack] WARN: %s\n' "$*" >&2
}

die() {
  printf '[dev-stack] ERROR: %s\n' "$*" >&2
  exit 1
}

require_command() {
  local cmd="$1"
  command -v "$cmd" >/dev/null 2>&1 || die "missing required command: $cmd"
}

strip_quotes() {
  local value="$1"
  value="${value%\"}"
  value="${value#\"}"
  value="${value%\'}"
  value="${value#\'}"
  printf '%s' "$value"
}

trim() {
  local value="$1"
  value="${value#"${value%%[![:space:]]*}"}"
  value="${value%"${value##*[![:space:]]}"}"
  printf '%s' "$value"
}

yaml_get() {
  local section="$1"
  local key="$2"
  awk -v section="$section" -v key="$key" '
    BEGIN {
      in_section = 0
    }
    /^[[:space:]]*#/ {
      next
    }
    {
      raw = $0
      sub(/[[:space:]]+#.*/, "", raw)
    }
    raw ~ "^[[:space:]]*" section ":[[:space:]]*$" {
      in_section = 1
      next
    }
    in_section && raw ~ "^[^[:space:]]" {
      in_section = 0
    }
    in_section && raw ~ "^[[:space:]]*" key ":[[:space:]]*" {
      sub("^[[:space:]]*" key ":[[:space:]]*", "", raw)
      gsub(/^[[:space:]]+|[[:space:]]+$/, "", raw)
      print raw
      exit
    }
  ' "$CONFIG_FILE"
}

process_alive() {
  local pid="$1"
  [[ -n "$pid" ]] || return 1
  kill -0 "$pid" >/dev/null 2>&1
}

listening_pid_on_port() {
  local port="$1"
  local pid=""

  if command -v lsof >/dev/null 2>&1; then
    pid="$(lsof -nP -iTCP:"$port" -sTCP:LISTEN -t 2>/dev/null | head -n 1 || true)"
  elif command -v ss >/dev/null 2>&1; then
    pid="$(ss -ltnp "( sport = :$port )" 2>/dev/null | awk -F 'pid=' 'NR>1 && NF > 1 {split($2, a, /[,)]/); print a[1]; exit}' || true)"
  fi

  printf '%s' "$pid"
}

ensure_port_free() {
  local port="$1"
  local label="$2"
  local pid

  pid="$(listening_pid_on_port "$port")"
  if [[ -n "$pid" ]]; then
    die "$label port $port is already in use by pid $pid; stop the existing process first"
  fi
}

pid_file_for() {
  local name="$1"
  printf '%s/%s.pid' "$STATE_DIR" "$name"
}

log_file_for() {
  local name="$1"
  printf '%s/%s.log' "$LOG_DIR" "$name"
}

read_pid_file() {
  local file="$1"
  [[ -f "$file" ]] || return 1
  tr -d '[:space:]' <"$file"
}

wait_for_http() {
  local url="$1"
  local label="$2"
  local deadline=$((SECONDS + WAIT_TIMEOUT_SECONDS))
  while (( SECONDS < deadline )); do
    if curl -fsS --max-time 2 "$url" >/dev/null 2>&1; then
      return 0
    fi
    sleep 1
  done
  die "$label did not become ready at $url within ${WAIT_TIMEOUT_SECONDS}s"
}

backend_health_url() {
  printf 'http://%s:%s/health' "$BACKEND_HEALTH_HOST" "$BACKEND_PORT"
}

backend_health_ok() {
  local body
  body="$(curl -fsS --max-time 2 "$(backend_health_url)" 2>/dev/null || true)"
  [[ "$body" == *'"status"'* && "$body" == *'"ok"'* ]]
}

maybe_reuse_existing_backend() {
  local pid="$1"
  if backend_health_ok; then
    log "backend already available at $(backend_health_url) (pid $pid); reusing existing process"
    return 0
  fi
  return 1
}

wait_for_exit() {
  local pid="$1"
  local label="$2"
  local deadline=$((SECONDS + 10))
  while (( SECONDS < deadline )); do
    if ! process_alive "$pid"; then
      return 0
    fi
    sleep 1
  done
  die "$label (pid $pid) did not stop in time"
}

parse_args() {
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --config)
        [[ $# -ge 2 ]] || die "--config requires a value"
        CONFIG_FILE="$2"
        shift 2
        ;;
      --with-xray)
        WITH_XRAY="yes"
        shift
        ;;
      --without-xray)
        WITH_XRAY="no"
        shift
        ;;
      --xray-bin)
        [[ $# -ge 2 ]] || die "--xray-bin requires a value"
        XRAY_BIN="$2"
        shift 2
        ;;
      --xray-config)
        [[ $# -ge 2 ]] || die "--xray-config requires a value"
        XRAY_CONFIG_FILE="$2"
        shift 2
        ;;
      --frontend-host)
        [[ $# -ge 2 ]] || die "--frontend-host requires a value"
        FRONTEND_HOST="$2"
        shift 2
        ;;
      --frontend-port)
        [[ $# -ge 2 ]] || die "--frontend-port requires a value"
        FRONTEND_PORT="$2"
        shift 2
        ;;
      --dry-run)
        DRY_RUN=1
        shift
        ;;
      --help|-h)
        usage
        exit 0
        ;;
      *)
        die "unknown argument: $1"
        ;;
    esac
  done
}

resolve_config() {
  CONFIG_FILE="$(cd "$(dirname "$CONFIG_FILE")" && pwd)/$(basename "$CONFIG_FILE")"
  [[ -f "$CONFIG_FILE" ]] || die "config file not found: $CONFIG_FILE"

  BACKEND_HOST="${SERVER_HOST:-$(yaml_get server host)}"
  BACKEND_PORT="${SERVER_PORT:-$(yaml_get server port)}"
  DB_HOST="${DATABASE_HOST:-$(yaml_get database host)}"
  DB_PORT="${DATABASE_PORT:-$(yaml_get database port)}"
  DB_USER="${DATABASE_USER:-$(yaml_get database user)}"
  DB_PASSWORD="${DATABASE_PASSWORD:-$(yaml_get database password)}"
  DB_NAME="${DATABASE_DBNAME:-$(yaml_get database dbname)}"
  DB_SSLMODE="${DATABASE_SSLMODE:-$(yaml_get database sslmode)}"
  REDIS_HOST="${REDIS_HOST:-$(yaml_get redis host)}"
  REDIS_PORT="${REDIS_PORT:-$(yaml_get redis port)}"
  REDIS_PASSWORD="${REDIS_PASSWORD:-$(yaml_get redis password)}"
  REDIS_DB="${REDIS_DB:-$(yaml_get redis db)}"
  REDIS_ENABLE_TLS="${REDIS_ENABLE_TLS:-$(yaml_get redis enable_tls)}"

  BACKEND_HOST="$(trim "$(strip_quotes "${BACKEND_HOST:-}")")"
  BACKEND_PORT="$(trim "$(strip_quotes "${BACKEND_PORT:-}")")"
  DB_HOST="$(trim "$(strip_quotes "${DB_HOST:-}")")"
  DB_PORT="$(trim "$(strip_quotes "${DB_PORT:-}")")"
  DB_USER="$(trim "$(strip_quotes "${DB_USER:-}")")"
  DB_PASSWORD="$(trim "$(strip_quotes "${DB_PASSWORD:-}")")"
  DB_NAME="$(trim "$(strip_quotes "${DB_NAME:-}")")"
  DB_SSLMODE="$(trim "$(strip_quotes "${DB_SSLMODE:-disable}")")"
  REDIS_HOST="$(trim "$(strip_quotes "${REDIS_HOST:-}")")"
  REDIS_PORT="$(trim "$(strip_quotes "${REDIS_PORT:-}")")"
  REDIS_PASSWORD="$(trim "$(strip_quotes "${REDIS_PASSWORD:-}")")"
  REDIS_DB="$(trim "$(strip_quotes "${REDIS_DB:-0}")")"
  REDIS_ENABLE_TLS="$(trim "$(strip_quotes "${REDIS_ENABLE_TLS:-false}")")"

  [[ -n "$BACKEND_PORT" ]] || die "server.port is empty in $CONFIG_FILE"
  [[ -n "$DB_HOST" && -n "$DB_PORT" && -n "$DB_USER" && -n "$DB_NAME" ]] || die "database config is incomplete in $CONFIG_FILE"
  [[ -n "$REDIS_HOST" && -n "$REDIS_PORT" ]] || die "redis config is incomplete in $CONFIG_FILE"

  case "$BACKEND_HOST" in
    ""|0.0.0.0|::)
      BACKEND_HEALTH_HOST="127.0.0.1"
      ;;
    *)
      BACKEND_HEALTH_HOST="$BACKEND_HOST"
      ;;
  esac
}

resolve_xray() {
  case "$WITH_XRAY" in
    no)
      return 0
      ;;
    yes|auto)
      ;;
    *)
      die "invalid xray mode: $WITH_XRAY"
      ;;
  esac

  if [[ -z "$XRAY_BIN" ]]; then
    XRAY_BIN="$(command -v xray || true)"
  fi

  if [[ -z "$XRAY_BIN" ]]; then
    maybe_extract_bundled_xray
  fi
  if [[ -z "$XRAY_CONFIG_FILE" && -n "$XRAY_BIN" ]]; then
    ensure_default_xray_config
  fi

  if [[ "$WITH_XRAY" == "auto" && ( -z "$XRAY_BIN" || -z "$XRAY_CONFIG_FILE" ) ]]; then
    return 0
  fi

  [[ -n "$XRAY_BIN" ]] || die "xray binary not found; set XRAY_BIN or use --xray-bin"
  XRAY_BIN="$(cd "$(dirname "$XRAY_BIN")" && pwd)/$(basename "$XRAY_BIN")"
  [[ -x "$XRAY_BIN" ]] || die "xray binary is not executable: $XRAY_BIN"
  [[ -n "$XRAY_CONFIG_FILE" ]] || die "xray config file is required; set XRAY_CONFIG_FILE or use --xray-config"
  XRAY_CONFIG_FILE="$(cd "$(dirname "$XRAY_CONFIG_FILE")" && pwd)/$(basename "$XRAY_CONFIG_FILE")"
  XRAY_WORKDIR="$(cd "$XRAY_WORKDIR" && pwd)"
  [[ -f "$XRAY_CONFIG_FILE" ]] || die "xray config file not found: $XRAY_CONFIG_FILE"
}

maybe_extract_bundled_xray() {
  [[ -n "$XRAY_BIN" ]] && return 0
  [[ -f "$XRAY_ZIP_FILE" ]] || return 0

  require_command unzip
  local extract_dir="$STATE_DIR/xray-core"
  mkdir -p "$extract_dir"
  unzip -qo "$XRAY_ZIP_FILE" -d "$extract_dir"
  [[ -f "$extract_dir/xray" ]] || die "bundled xray zip did not contain xray binary: $XRAY_ZIP_FILE"
  chmod +x "$extract_dir/xray"
  XRAY_BIN="$extract_dir/xray"
}

ensure_default_xray_config() {
  [[ -n "$XRAY_CONFIG_FILE" ]] && return 0
  mkdir -p "$STATE_DIR"
  XRAY_CONFIG_FILE="$STATE_DIR/xray-dev.json"
  cat >"$XRAY_CONFIG_FILE" <<'EOF'
{
  "log": {
    "loglevel": "warning"
  },
  "inbounds": [
    {
      "tag": "sub2api-dev-in",
      "listen": "127.0.0.1",
      "port": 10808,
      "protocol": "socks",
      "settings": {
        "auth": "noauth",
        "udp": true
      }
    }
  ],
  "outbounds": [
    {
      "tag": "direct",
      "protocol": "freedom",
      "settings": {}
    }
  ],
  "routing": {
    "domainStrategy": "AsIs",
    "rules": [
      {
        "type": "field",
        "inboundTag": ["sub2api-dev-in"],
        "outboundTag": "direct"
      }
    ]
  }
}
EOF
}

check_tools() {
  require_command bash
  require_command go
  require_command pnpm
  require_command curl
  require_command psql
  require_command redis-cli
  if [[ "$WITH_XRAY" != "no" ]]; then
    resolve_xray
  fi
}

check_database() {
  local ready_ok=1
  if command -v pg_isready >/dev/null 2>&1; then
    if PGPASSWORD="$DB_PASSWORD" pg_isready -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_PROBE_DB" >/dev/null 2>&1; then
      ready_ok=0
    fi
  fi

  if [[ $ready_ok -ne 0 ]]; then
    if ! PGPASSWORD="$DB_PASSWORD" psql \
      -h "$DB_HOST" \
      -p "$DB_PORT" \
      -U "$DB_USER" \
      -d "$DB_PROBE_DB" \
      -Atqc 'SELECT 1' >/dev/null 2>&1; then
      die "PostgreSQL is not reachable at ${DB_HOST}:${DB_PORT} using user ${DB_USER}"
    fi
  fi

  local escaped_db_name="${DB_NAME//\'/\'\'}"
  local db_exists
  db_exists="$(PGPASSWORD="$DB_PASSWORD" psql \
    -h "$DB_HOST" \
    -p "$DB_PORT" \
    -U "$DB_USER" \
    -d "$DB_PROBE_DB" \
    -Atqc "SELECT 1 FROM pg_database WHERE datname = '${escaped_db_name}'" 2>/dev/null | tr -d '[:space:]')"

  if [[ "$db_exists" != "1" ]]; then
    if [[ "$CREATE_DB_IF_MISSING" == "1" ]]; then
      local quoted_db_name="${DB_NAME//\"/\"\"}"
      log "creating missing database: $DB_NAME"
      PGPASSWORD="$DB_PASSWORD" psql \
        -h "$DB_HOST" \
        -p "$DB_PORT" \
        -U "$DB_USER" \
        -d "$DB_PROBE_DB" \
        -v ON_ERROR_STOP=1 \
        -c "CREATE DATABASE \"$quoted_db_name\"" >/dev/null
    else
      die "database '$DB_NAME' does not exist; set CREATE_DB_IF_MISSING=1 if you want the script to create it"
    fi
  fi

  log "PostgreSQL check passed: ${DB_HOST}:${DB_PORT}/${DB_NAME}"
}

check_redis() {
  local redis_cmd=(redis-cli -h "$REDIS_HOST" -p "$REDIS_PORT")
  if [[ "${REDIS_ENABLE_TLS,,}" == "true" ]]; then
    redis_cmd+=(--tls)
  fi
  if [[ -n "$REDIS_PASSWORD" ]]; then
    redis_cmd+=(--no-auth-warning -a "$REDIS_PASSWORD")
  fi

  local redis_out
  if ! redis_out="$("${redis_cmd[@]}" ping 2>/dev/null)"; then
    die "Redis is not reachable at ${REDIS_HOST}:${REDIS_PORT}"
  fi
  redis_out="$(printf '%s' "$redis_out" | tr -d '[:space:]')"
  [[ "$redis_out" == "PONG" ]] || die "Redis ping returned unexpected result: $redis_out"

  log "Redis check passed: ${REDIS_HOST}:${REDIS_PORT}/db${REDIS_DB}"
}

check_stack() {
  resolve_config
  check_tools
  check_database
  check_redis

  if [[ "$WITH_XRAY" == "yes" ]]; then
    resolve_xray
    log "Xray check passed: $XRAY_BIN -c $XRAY_CONFIG_FILE"
  elif [[ "$WITH_XRAY" == "auto" ]]; then
    if [[ -n "$XRAY_BIN" && -n "$XRAY_CONFIG_FILE" ]]; then
      resolve_xray
      log "Xray check passed: $XRAY_BIN -c $XRAY_CONFIG_FILE"
    else
      warn "skipping Xray startup because XRAY_BIN or XRAY_CONFIG_FILE is not configured"
    fi
  fi
}

ensure_dirs() {
  mkdir -p "$STATE_DIR" "$LOG_DIR"
}

maybe_install_frontend_deps() {
  if [[ -d "$ROOT_DIR/frontend/node_modules" ]]; then
    return 0
  fi
  if [[ "$AUTO_INSTALL_FRONTEND_DEPS" != "1" ]]; then
    die "frontend/node_modules is missing; run 'pnpm -C frontend install' or set AUTO_INSTALL_FRONTEND_DEPS=1"
  fi
  if [[ "$DRY_RUN" == "1" ]]; then
    log "[dry-run] pnpm -C frontend install"
    return 0
  fi
  log "installing frontend dependencies"
  pnpm -C "$ROOT_DIR/frontend" install
}

start_xray() {
  local pid_file log_file pid
  if [[ "$WITH_XRAY" == "no" ]]; then
    return 0
  fi
  if [[ "$WITH_XRAY" == "auto" && ( -z "$XRAY_BIN" || -z "$XRAY_CONFIG_FILE" ) ]]; then
    return 0
  fi

  pid_file="$(pid_file_for xray)"
  log_file="$(log_file_for xray)"
  if pid="$(read_pid_file "$pid_file" 2>/dev/null || true)" && process_alive "$pid"; then
    log "xray already running with pid $pid"
    return 0
  fi

  if [[ "$DRY_RUN" == "1" ]]; then
    log "[dry-run] (cd $XRAY_WORKDIR && $XRAY_BIN run -c $XRAY_CONFIG_FILE >$log_file 2>&1 &)"
    return 0
  fi

  log "starting xray"
  (
    cd "$XRAY_WORKDIR"
    exec "$XRAY_BIN" run -c "$XRAY_CONFIG_FILE"
  ) >"$log_file" 2>&1 &
  pid=$!
  printf '%s\n' "$pid" >"$pid_file"
  sleep 1
  process_alive "$pid" || die "xray exited early; check $log_file"
  log "xray started on pid $pid"
}

start_backend() {
  local pid_file log_file pid port_pid
  pid_file="$(pid_file_for backend)"
  log_file="$(log_file_for backend)"
  if pid="$(read_pid_file "$pid_file" 2>/dev/null || true)" && process_alive "$pid"; then
    log "backend already running with pid $pid"
    return 0
  fi

  port_pid="$(listening_pid_on_port "$BACKEND_PORT")"
  if [[ -n "$port_pid" ]]; then
    if maybe_reuse_existing_backend "$port_pid"; then
      return 0
    fi
    die "backend port $BACKEND_PORT is already in use by pid $port_pid; stop the existing process first"
  fi

  if [[ "$DRY_RUN" == "1" ]]; then
    log "[dry-run] (cd $ROOT_DIR/backend && DATA_DIR=$(dirname "$CONFIG_FILE") XRAY_BINARY_PATH=$XRAY_BIN XRAY_RUNTIME_DIR=$STATE_DIR/xray-managed go run ./cmd/server >$log_file 2>&1 &)"
    return 0
  fi

  log "starting backend"
  (
    cd "$ROOT_DIR/backend"
    exec env DATA_DIR="$(dirname "$CONFIG_FILE")" XRAY_BINARY_PATH="$XRAY_BIN" XRAY_RUNTIME_DIR="$STATE_DIR/xray-managed" go run ./cmd/server
  ) >"$log_file" 2>&1 &
  pid=$!
  printf '%s\n' "$pid" >"$pid_file"
  wait_for_http "http://${BACKEND_HEALTH_HOST}:${BACKEND_PORT}/health" "backend"
  log "backend started on pid $pid"
}

start_frontend() {
  local pid_file log_file pid
  pid_file="$(pid_file_for frontend)"
  log_file="$(log_file_for frontend)"
  if pid="$(read_pid_file "$pid_file" 2>/dev/null || true)" && process_alive "$pid"; then
    log "frontend already running with pid $pid"
    return 0
  fi

  ensure_port_free "$FRONTEND_PORT" "frontend"

  maybe_install_frontend_deps

  if [[ "$DRY_RUN" == "1" ]]; then
    log "[dry-run] (cd $ROOT_DIR/frontend && pnpm dev --host $FRONTEND_HOST --port $FRONTEND_PORT >$log_file 2>&1 &)"
    return 0
  fi

  log "starting frontend"
  (
    cd "$ROOT_DIR/frontend"
    exec pnpm dev --host "$FRONTEND_HOST" --port "$FRONTEND_PORT"
  ) >"$log_file" 2>&1 &
  pid=$!
  printf '%s\n' "$pid" >"$pid_file"
  wait_for_http "http://${FRONTEND_HOST}:${FRONTEND_PORT}" "frontend"
  log "frontend started on pid $pid"
}

stop_process() {
  local name="$1"
  local pid_file pid
  pid_file="$(pid_file_for "$name")"
  if ! pid="$(read_pid_file "$pid_file" 2>/dev/null || true)"; then
    log "$name is not tracked"
    return 0
  fi
  if [[ -z "$pid" ]]; then
    rm -f "$pid_file"
    return 0
  fi

  if [[ "$DRY_RUN" == "1" ]]; then
    log "[dry-run] kill $pid ($name)"
    return 0
  fi

  if process_alive "$pid"; then
    log "stopping $name (pid $pid)"
    kill "$pid" >/dev/null 2>&1 || true
    wait_for_exit "$pid" "$name"
  else
    log "$name pid file exists but process is already gone"
  fi
  rm -f "$pid_file"
}

show_status() {
  ensure_dirs
  for name in xray backend frontend; do
    local pid_file pid log_file
    pid_file="$(pid_file_for "$name")"
    log_file="$(log_file_for "$name")"
    if pid="$(read_pid_file "$pid_file" 2>/dev/null || true)" && process_alive "$pid"; then
      printf '%-8s running  pid=%s  log=%s\n' "$name" "$pid" "$log_file"
    else
      printf '%-8s stopped  log=%s\n' "$name" "$log_file"
    fi
  done
}

smoke_test() {
  resolve_config
  require_command curl

  check_database
  check_redis
  wait_for_http "http://${BACKEND_HEALTH_HOST}:${BACKEND_PORT}/health" "backend"
  wait_for_http "http://${FRONTEND_HOST}:${FRONTEND_PORT}" "frontend"

  if [[ "$WITH_XRAY" == "yes" ]]; then
    local xray_pid
    xray_pid="$(read_pid_file "$(pid_file_for xray)" 2>/dev/null || true)"
    [[ -n "$xray_pid" ]] || die "xray pid file is missing"
    process_alive "$xray_pid" || die "xray is not running"
  fi

  log "smoke test passed"
}

main() {
  parse_args "$@"

  case "$COMMAND" in
    check)
      check_stack
      ;;
    start)
      check_stack
      ensure_dirs
      start_xray
      start_backend
      start_frontend
      show_status
      ;;
    stop)
      ensure_dirs
      stop_process frontend
      stop_process backend
      stop_process xray
      show_status
      ;;
    restart)
      ensure_dirs
      stop_process frontend
      stop_process backend
      stop_process xray
      check_stack
      start_xray
      start_backend
      start_frontend
      show_status
      ;;
    status)
      show_status
      ;;
    test)
      smoke_test
      ;;
    help|-h|--help|"")
      usage
      ;;
    *)
      die "unknown command: $COMMAND"
      ;;
  esac
}

main "$@"
