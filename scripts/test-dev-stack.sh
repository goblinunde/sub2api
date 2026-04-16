#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SCRIPT_PATH="$ROOT_DIR/scripts/dev-stack.sh"

tmp_dir="$(mktemp -d)"
cleanup() {
  rm -rf "$tmp_dir"
}
trap cleanup EXIT

mkdir -p "$tmp_dir/bin"

cat >"$tmp_dir/config.yaml" <<'EOF'
server:
  host: 127.0.0.1
  port: 8080
database:
  host: 127.0.0.1
  port: 5432
  user: sub2api
  password: sub2api
  dbname: sub2api
  sslmode: disable
redis:
  host: 127.0.0.1
  port: 6379
  password: ""
  db: 0
  enable_tls: false
EOF

cat >"$tmp_dir/xray.json" <<'EOF'
{
  "log": {
    "loglevel": "warning"
  },
  "inbounds": [],
  "outbounds": []
}
EOF

cat >"$tmp_dir/bin/pg_isready" <<'EOF'
#!/usr/bin/env bash
exit 0
EOF

cat >"$tmp_dir/bin/psql" <<'EOF'
#!/usr/bin/env bash
if [[ "$*" == *"SELECT 1 FROM pg_database"* ]]; then
  printf '1\n'
fi
exit 0
EOF

cat >"$tmp_dir/bin/redis-cli" <<'EOF'
#!/usr/bin/env bash
printf 'PONG\n'
exit 0
EOF

cat >"$tmp_dir/bin/go" <<'EOF'
#!/usr/bin/env bash
exit 0
EOF

cat >"$tmp_dir/bin/pnpm" <<'EOF'
#!/usr/bin/env bash
exit 0
EOF

cat >"$tmp_dir/bin/xray" <<'EOF'
#!/usr/bin/env bash
exit 0
EOF

chmod +x \
  "$tmp_dir/bin/pg_isready" \
  "$tmp_dir/bin/psql" \
  "$tmp_dir/bin/redis-cli" \
  "$tmp_dir/bin/go" \
  "$tmp_dir/bin/pnpm" \
  "$tmp_dir/bin/xray"

mkdir -p "$tmp_dir/xray-bundle"
cat >"$tmp_dir/xray-bundle/xray" <<'EOF'
#!/usr/bin/env bash
exit 0
EOF
chmod +x "$tmp_dir/xray-bundle/xray"
(cd "$tmp_dir/xray-bundle" && zip -q "$tmp_dir/xray-bundle.zip" xray)

check_output="$(
  PATH="$tmp_dir/bin:$PATH" \
    bash "$SCRIPT_PATH" check --dry-run --config "$tmp_dir/config.yaml" --with-xray --xray-config "$tmp_dir/xray.json"
)"

printf '%s\n' "$check_output" | grep -F "PostgreSQL check passed" >/dev/null
printf '%s\n' "$check_output" | grep -F "Redis check passed" >/dev/null
printf '%s\n' "$check_output" | grep -F "Xray check passed" >/dev/null

start_output="$(
  PATH="$tmp_dir/bin:$PATH" \
    bash "$SCRIPT_PATH" start --dry-run --config "$tmp_dir/config.yaml" --with-xray --xray-config "$tmp_dir/xray.json"
)"

printf '%s\n' "$start_output" | grep -F "[dry-run] (cd $ROOT_DIR && " >/dev/null
printf '%s\n' "$start_output" | grep -F "go run ./cmd/server" >/dev/null
printf '%s\n' "$start_output" | grep -F "pnpm dev --host 127.0.0.1 --port 8990" >/dev/null

auto_xray_output="$(
  PATH="$tmp_dir/bin:$PATH" \
    XRAY_ZIP_FILE="$tmp_dir/xray-bundle.zip" \
    bash "$SCRIPT_PATH" start --dry-run --config "$tmp_dir/config.yaml"
)"

printf '%s\n' "$auto_xray_output" | grep -F "Xray check passed" >/dev/null
printf '%s\n' "$auto_xray_output" | grep -F "xray run -c" >/dev/null
printf '%s\n' "$auto_xray_output" | grep -F "XRAY_BINARY_PATH=" >/dev/null

cat >"$tmp_dir/bin/lsof" <<'EOF'
#!/usr/bin/env bash
if [[ "$*" == *"-iTCP:8080"* ]]; then
  printf '4242\n'
fi
exit 0
EOF
chmod +x "$tmp_dir/bin/lsof"

set +e
port_conflict_output="$(
  PATH="$tmp_dir/bin:$PATH" \
    bash "$SCRIPT_PATH" start --dry-run --config "$tmp_dir/config.yaml" --without-xray 2>&1
)"
port_conflict_status=$?
set -e

[[ $port_conflict_status -ne 0 ]]
printf '%s\n' "$port_conflict_output" | grep -F "backend port 8080 is already in use by pid 4242" >/dev/null

cat >"$tmp_dir/bin/curl" <<'EOF'
#!/usr/bin/env bash
if [[ "$*" == *"http://127.0.0.1:8080/health"* ]]; then
  printf '{"status":"ok"}\n'
  exit 0
fi
exit 1
EOF
chmod +x "$tmp_dir/bin/curl"

healthy_backend_output="$(
  PATH="$tmp_dir/bin:$PATH" \
    bash "$SCRIPT_PATH" start --dry-run --config "$tmp_dir/config.yaml" --without-xray
)"

printf '%s\n' "$healthy_backend_output" | grep -F "backend already available at http://127.0.0.1:8080/health (pid 4242); reusing existing process" >/dev/null
printf '%s\n' "$healthy_backend_output" | grep -F "pnpm dev --host 127.0.0.1 --port 8990" >/dev/null
