#!/usr/bin/env bash
# LexCog V2 dedicated-cloud preflight checker.
#
# Default mode is static and safe: it reads configuration, checks required
# files, validates isolation-sensitive environment variables, and reports
# gaps. Pass --live to also attempt local service checks.

set -o pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

ENV_FILE="$PROJECT_ROOT/.env"
LIVE_CHECKS=false
STRICT=false
APP_URL=""

errors=0
warnings=0

usage() {
  cat <<'EOF'
Usage: scripts/lex-v2-dedicated-cloud-check.sh [options]

Options:
  --env-file PATH   Load environment variables from PATH (default: .env)
  --live            Run optional local connectivity checks
  --app-url URL     App health URL for --live (default: http://localhost:${APP_PORT:-8080})
  --strict          Treat warnings as failures
  -h, --help        Show this help

The script is intended for LexCog V2 dedicated-cloud delivery preflight:
database, Redis, storage, vector retrieval, encryption, audit retention,
observability, V2 migrations, and resource-isolation footguns.
EOF
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --env-file)
      ENV_FILE="${2:-}"
      shift 2
      ;;
    --live)
      LIVE_CHECKS=true
      shift
      ;;
    --app-url)
      APP_URL="${2:-}"
      shift 2
      ;;
    --strict)
      STRICT=true
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage
      exit 2
      ;;
  esac
done

green() { printf '\033[0;32m%s\033[0m\n' "$1"; }
yellow() { printf '\033[1;33m%s\033[0m\n' "$1"; }
red() { printf '\033[0;31m%s\033[0m\n' "$1"; }
blue() { printf '\033[0;34m%s\033[0m\n' "$1"; }

info() {
  blue "[INFO] $1"
}

pass() {
  green "[PASS] $1"
}

warn() {
  warnings=$((warnings + 1))
  yellow "[WARN] $1"
}

fail() {
  errors=$((errors + 1))
  red "[FAIL] $1"
}

report_fail() {
  red "[FAIL] $1"
}

value_of() {
  local name="$1"
  printf '%s' "${!name:-}"
}

mask_value() {
  local value="$1"
  if [ -z "$value" ]; then
    printf '<empty>'
  else
    printf 'set (%s chars)' "${#value}"
  fi
}

require_file() {
  local path="$1"
  local description="$2"
  if [ -f "$PROJECT_ROOT/$path" ]; then
    pass "$description: $path"
  else
    fail "$description missing: $path"
  fi
}

require_var() {
  local name="$1"
  local description="$2"
  local value
  value="$(value_of "$name")"
  if [ -n "$value" ]; then
    pass "$description: $name=$(mask_value "$value")"
  else
    fail "$description missing: $name"
  fi
}

recommend_var() {
  local name="$1"
  local description="$2"
  local value
  value="$(value_of "$name")"
  if [ -n "$value" ]; then
    pass "$description: $name=$(mask_value "$value")"
  else
    warn "$description not configured: $name"
  fi
}

require_exact_length() {
  local name="$1"
  local expected="$2"
  local description="$3"
  local value
  value="$(value_of "$name")"
  if [ -z "$value" ]; then
    fail "$description missing: $name"
  elif [ "${#value}" -eq "$expected" ]; then
    pass "$description: $name is $expected bytes"
  else
    fail "$description invalid: $name is ${#value} bytes, expected $expected"
  fi
}

warn_if_default() {
  local name="$1"
  local default_value="$2"
  local description="$3"
  local value
  value="$(value_of "$name")"
  if [ -n "$value" ] && [ "$value" = "$default_value" ]; then
    warn "$description uses the documented example value: $name"
  fi
}

require_one_of() {
  local name="$1"
  local description="$2"
  shift 2
  local value
  value="$(value_of "$name")"
  if [ -z "$value" ]; then
    fail "$description missing: $name"
    return
  fi
  local allowed
  for allowed in "$@"; do
    if [ "$value" = "$allowed" ]; then
      pass "$description: $name=$value"
      return
    fi
  done
  fail "$description invalid: $name=$value (allowed: $*)"
}

require_positive_integer() {
  local name="$1"
  local description="$2"
  local value
  value="$(value_of "$name")"
  if [ -z "$value" ]; then
    fail "$description missing: $name"
  elif printf '%s' "$value" | grep -Eq '^[1-9][0-9]*$'; then
    pass "$description: $name=$value"
  else
    fail "$description invalid: $name must be a positive integer"
  fi
}

require_duration() {
  local name="$1"
  local description="$2"
  local value
  value="$(value_of "$name")"
  if [ -z "$value" ]; then
    fail "$description missing: $name"
  elif printf '%s' "$value" | grep -Eq '^[1-9][0-9]*(m|h|d)$'; then
    pass "$description: $name=$value"
  else
    fail "$description invalid: $name must be a positive duration such as 15m, 4h, or 1d"
  fi
}

require_backup_policy() {
  local name="$1"
  local description="$2"
  local value
  value="$(value_of "$name")"
  if [ -z "$value" ]; then
    fail "$description missing: $name"
  elif [ "${#value}" -ge 12 ] && printf '%s' "$value" | grep -Eiq '(backup|snapshot|wal|pitr|replica|restore|full|incremental)'; then
    pass "$description: $name=$(mask_value "$value")"
  else
    fail "$description invalid: $name must describe a real backup policy"
  fi
}

require_true() {
  local name="$1"
  local description="$2"
  local value
  value="$(value_of "$name")"
  if [ "$value" = "true" ]; then
    pass "$description: $name=true"
  elif [ -z "$value" ]; then
    fail "$description missing: $name"
  else
    fail "$description invalid: $name must be true"
  fi
}

require_redis_prefix() {
  local name="$1"
  local description="$2"
  local value
  value="$(value_of "$name")"
  if [ -z "$value" ]; then
    fail "$description missing: $name"
  elif [ "$value" = "stream:" ]; then
    fail "$description invalid: $name must not use the shared example prefix stream:"
  elif [ "${#value}" -lt 12 ]; then
    fail "$description invalid: $name must be at least 12 characters and identify the customer environment"
  elif ! printf '%s' "$value" | grep -Eq ':$'; then
    fail "$description invalid: $name must end with ':' so queue keys remain namespaced"
  elif printf '%s' "$value" | grep -Eiq '^(demo|test|dev|local|default|stream):'; then
    fail "$description invalid: $name must identify the customer environment, not a shared demo/dev namespace"
  else
    pass "$description: $name=$(mask_value "$value")"
  fi
}

require_csv_contains() {
  local list_name="$1"
  local expected_name="$2"
  local description="$3"
  local list_value expected_value item
  list_value="$(value_of "$list_name")"
  expected_value="$(value_of "$expected_name")"
  if [ -z "$list_value" ]; then
    fail "$description missing: $list_name"
    return
  fi
  if [ -z "$expected_value" ]; then
    fail "$description cannot be checked because $expected_name is empty"
    return
  fi
  IFS=',' read -ra items <<< "$list_value"
  for item in "${items[@]}"; do
    item="${item#"${item%%[![:space:]]*}"}"
    item="${item%"${item##*[![:space:]]}"}"
    if [ "$item" = "$expected_value" ]; then
      pass "$description: $list_name includes $expected_name=$expected_value"
      return
    fi
  done
  fail "$description invalid: $list_name must include $expected_name=$expected_value"
}

compose_cmd() {
  if docker compose version >/dev/null 2>&1; then
    docker compose "$@"
  elif command -v docker-compose >/dev/null 2>&1; then
    docker-compose "$@"
  else
    return 127
  fi
}

check_storage_env() {
  local storage_type
  storage_type="$(value_of STORAGE_TYPE)"
  require_one_of STORAGE_TYPE "Storage backend" local minio cos tos s3 obs oss ks3

  case "$storage_type" in
    local)
      require_var LOCAL_STORAGE_BASE_DIR "Local storage base directory"
      warn "Dedicated-cloud deployments should document how LOCAL_STORAGE_BASE_DIR is backed up and isolated"
      ;;
    minio)
      require_var MINIO_ENDPOINT "MinIO endpoint"
      require_var MINIO_ACCESS_KEY_ID "MinIO access key"
      require_var MINIO_SECRET_ACCESS_KEY "MinIO secret key"
      require_var MINIO_BUCKET_NAME "MinIO bucket"
      ;;
    cos)
      require_var COS_SECRET_ID "COS secret id"
      require_var COS_SECRET_KEY "COS secret key"
      require_var COS_REGION "COS region"
      require_var COS_BUCKET_NAME "COS bucket"
      ;;
    tos)
      require_var TOS_ENDPOINT "TOS endpoint"
      require_var TOS_REGION "TOS region"
      require_var TOS_ACCESS_KEY "TOS access key"
      require_var TOS_SECRET_KEY "TOS secret key"
      require_var TOS_BUCKET_NAME "TOS bucket"
      ;;
    s3)
      require_var S3_ENDPOINT "S3 endpoint"
      require_var S3_REGION "S3 region"
      require_var S3_ACCESS_KEY "S3 access key"
      require_var S3_SECRET_KEY "S3 secret key"
      require_var S3_BUCKET_NAME "S3 bucket"
      ;;
    obs)
      require_var OBS_ENDPOINT "OBS endpoint"
      require_var OBS_REGION "OBS region"
      require_var OBS_ACCESS_KEY "OBS access key"
      require_var OBS_SECRET_KEY "OBS secret key"
      require_var OBS_BUCKET_NAME "OBS bucket"
      ;;
    oss)
      require_var OSS_ENDPOINT "OSS endpoint"
      require_var OSS_REGION "OSS region"
      require_var OSS_ACCESS_KEY "OSS access key"
      require_var OSS_SECRET_KEY "OSS secret key"
      require_var OSS_BUCKET_NAME "OSS bucket"
      ;;
    ks3)
      require_var KS3_ENDPOINT "KS3 endpoint"
      require_var KS3_REGION "KS3 region"
      require_var KS3_ACCESS_KEY "KS3 access key"
      require_var KS3_SECRET_KEY "KS3 secret key"
      require_var KS3_BUCKET_NAME "KS3 bucket"
      ;;
  esac
}

check_vector_env() {
  local driver
  driver="$(value_of RETRIEVE_DRIVER)"
  if [ -z "$driver" ]; then
    warn "RETRIEVE_DRIVER is empty; app defaults may apply, but dedicated-cloud handoff should make it explicit"
    return
  fi
  pass "Vector retrieval driver: RETRIEVE_DRIVER=$driver"

  case "$driver" in
    postgres)
      pass "Postgres retrieval uses the primary database"
      ;;
    qdrant)
      recommend_var QDRANT_HOST "Qdrant host"
      recommend_var QDRANT_COLLECTION "Qdrant collection"
      ;;
    milvus)
      recommend_var MILVUS_ADDRESS "Milvus address"
      recommend_var MILVUS_COLLECTION "Milvus collection"
      ;;
    weaviate)
      recommend_var WEAVIATE_HOST "Weaviate host"
      recommend_var WEAVIATE_GRPC_ADDRESS "Weaviate gRPC address"
      ;;
    doris)
      recommend_var DORIS_ADDR "Doris FE address"
      recommend_var DORIS_DATABASE "Doris database"
      recommend_var DORIS_TABLE_PREFIX "Doris table prefix"
      ;;
    elasticsearch_v7|elasticsearch_v8)
      require_var ELASTICSEARCH_ADDR "Elasticsearch address"
      recommend_var ELASTICSEARCH_INDEX "Elasticsearch index"
      ;;
    tencent_vectordb)
      require_var TENCENT_VECTORDB_ADDR "Tencent VectorDB address"
      require_var TENCENT_VECTORDB_USERNAME "Tencent VectorDB username"
      require_var TENCENT_VECTORDB_API_KEY "Tencent VectorDB API key"
      recommend_var TENCENT_VECTORDB_DATABASE "Tencent VectorDB database"
      recommend_var TENCENT_VECTORDB_COLLECTION "Tencent VectorDB collection"
      ;;
    *)
      warn "Unknown RETRIEVE_DRIVER=$driver; verify vector-store config manually"
      ;;
  esac
}

check_live() {
  info "Running optional live checks"

  if command -v docker >/dev/null 2>&1; then
    pass "docker command is available"
    if docker info >/dev/null 2>&1; then
      pass "Docker daemon is reachable"
    else
      warn "Docker daemon is not reachable"
    fi
  else
    warn "docker command is not available"
  fi

  if compose_cmd config >/dev/null 2>&1; then
    pass "Docker Compose configuration renders successfully"
  else
    warn "Docker Compose configuration did not render; run docker compose config for details"
  fi

  local url="$APP_URL"
  if [ -z "$url" ]; then
    url="http://localhost:${APP_PORT:-8080}/health"
  fi
  if ! printf '%s' "$url" | grep -Eq '/health$'; then
    url="${url%/}/health"
  fi

  if command -v curl >/dev/null 2>&1; then
    if curl -fsS --max-time 5 "$url" >/dev/null 2>&1; then
      pass "App health endpoint is reachable: $url"
    else
      warn "App health endpoint is not reachable: $url"
    fi
  else
    warn "curl is not available; skipping app health check"
  fi

  if command -v psql >/dev/null 2>&1; then
    local host port user db
    host="${DB_HOST:-localhost}"
    port="${DB_PORT:-5432}"
    user="${DB_USER:-postgres}"
    db="${DB_NAME:-postgres}"
    if PGPASSWORD="${DB_PASSWORD:-}" psql -h "$host" -p "$port" -U "$user" -d "$db" -tAc "select 1" >/dev/null 2>&1; then
      pass "PostgreSQL is reachable via psql"
    else
      warn "PostgreSQL psql check failed; verify host/port/network from the delivery runner"
    fi
  else
    warn "psql is not available; skipping PostgreSQL connectivity check"
  fi
}

echo ""
green "========================================"
green "  LexCog V2 Dedicated Cloud Preflight"
green "========================================"
echo ""

cd "$PROJECT_ROOT" || exit 2

if [ -n "$ENV_FILE" ] && [ -f "$ENV_FILE" ]; then
  info "Loading env file: $ENV_FILE"
  set -a
  # Normalize CRLF files before sourcing so Windows-edited .env files do not
  # leak trailing carriage returns into variable values.
  ENV_SOURCE="$(mktemp)"
  tr -d '\r' < "$ENV_FILE" > "$ENV_SOURCE"
  # shellcheck disable=SC1090
  . "$ENV_SOURCE"
  rm -f "$ENV_SOURCE"
  set +a
else
  warn "Env file not found; checking current process environment only: $ENV_FILE"
fi

info "Checking repository delivery artifacts"
require_file "docker-compose.yml" "Compose deployment file"
require_file "config/config.yaml" "Application config file"
require_file "migrations/versioned/000062_lex_v2_product_loop.up.sql" "Postgres V2 migration"
require_file "migrations/versioned/000062_lex_v2_product_loop.down.sql" "Postgres V2 rollback"
require_file "migrations/sqlite/000062_lex_v2_product_loop.up.sql" "SQLite V2 migration"
require_file "migrations/sqlite/000062_lex_v2_product_loop.down.sql" "SQLite V2 rollback"
require_file "docs/LexCog-V2专属云交付与迁移验收.md" "V2 delivery acceptance guide"
require_file "docs/LexCog-V2验收证据矩阵.md" "V2 evidence matrix"

echo ""
info "Checking core configuration"
require_one_of DB_DRIVER "Database driver" postgres mysql sqlite
if [ "$(value_of DB_DRIVER)" != "postgres" ]; then
  warn "Dedicated-cloud deployments should normally use DB_DRIVER=postgres"
fi
require_var DB_HOST "Database host"
require_var DB_PORT "Database port"
require_var DB_USER "Database user"
require_var DB_PASSWORD "Database password"
require_var DB_NAME "Database name"

if [ -n "$(value_of REDIS_ADDR)" ]; then
  pass "Redis address: REDIS_ADDR=$(mask_value "$(value_of REDIS_ADDR)")"
else
  warn "REDIS_ADDR is not set in the env file; docker-compose.yml injects redis:6379 for the app container"
fi
recommend_var REDIS_PASSWORD "Redis password"
recommend_var REDIS_DB "Redis database"
require_redis_prefix REDIS_PREFIX "Redis isolation prefix"

require_exact_length SYSTEM_AES_KEY 32 "System AES key"
warn_if_default SYSTEM_AES_KEY "weknora-system-aes-key-32bytes!!" "System AES key"
require_var JWT_SECRET "JWT secret"
warn_if_default JWT_SECRET "weknora-jwt-secret" "JWT secret"
recommend_var TENANT_AES_KEY "Tenant AES key"
warn_if_default TENANT_AES_KEY "weknorarag-api-key-secret-secret" "Tenant AES key"

echo ""
info "Checking storage and vector retrieval"
check_storage_env
check_vector_env

echo ""
info "Checking V2 enterprise delivery controls"
require_true WEKNORA_TENANT_ENABLE_RBAC "Tenant RBAC enforcement flag"
recommend_var WEKNORA_BOOTSTRAP_SYSTEM_ADMIN_EMAIL "Bootstrap system admin email"
require_positive_integer WEKNORA_AUDIT_RETENTION_DAYS "Audit retention days"
recommend_var LANGFUSE_HOST "Observability host"
recommend_var LANGFUSE_PUBLIC_KEY "Observability public key"
recommend_var LANGFUSE_SECRET_KEY "Observability secret key"
require_backup_policy LEXCOG_BACKUP_POLICY "Backup policy note"
require_duration LEXCOG_RPO "Recovery point objective"
require_duration LEXCOG_RTO "Recovery time objective"

if [ "$(value_of DISABLE_REGISTRATION)" != "true" ]; then
  warn "DISABLE_REGISTRATION is not true; dedicated-cloud handoff should confirm registration policy"
else
  pass "Registration is disabled for controlled enterprise onboarding"
fi

echo ""
info "Checking connector safety defaults"
recommend_var SSRF_WHITELIST "SSRF whitelist for approved internal connector/vector hosts"
recommend_var SSRF_WHITELIST_EXTRA "Docker-service SSRF whitelist extension"
recommend_var STORAGE_ALLOW_LIST "Allowed storage providers"
require_csv_contains STORAGE_ALLOW_LIST STORAGE_TYPE "Storage allow list"

if [ "$LIVE_CHECKS" = true ]; then
  echo ""
  check_live
fi

echo ""
green "========================================"
if [ "$STRICT" = true ] && [ "$warnings" -gt 0 ]; then
  fail "Strict mode treats $warnings warning(s) as failures"
fi

if [ "$errors" -eq 0 ]; then
  pass "Preflight completed with $warnings warning(s)"
else
  report_fail "Preflight completed with $errors error(s) and $warnings warning(s)"
fi
green "========================================"
echo ""

exit "$errors"
