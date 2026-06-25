#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DOMAIN="${DOMAIN:-}"
WEB_ROOT="${WEB_ROOT:-/var/www/dictionary-tg}"
ENABLE_TRANSLATION="${ENABLE_TRANSLATION:-1}"
START_INFRA="${START_INFRA:-0}"
APP_SERVICES=(api bot reindex-worker enrichment-worker)

cd "${ROOT_DIR}"

if [[ ! -f .env ]]; then
  echo "Missing .env in project root." >&2
  exit 1
fi

if [[ -n "${DOMAIN}" ]]; then
  npm --prefix frontend ci
  npm --prefix frontend run build
  sudo mkdir -p "${WEB_ROOT}"
  sudo rsync -a --delete frontend/dist/ "${WEB_ROOT}/"
fi

docker compose build

if [[ "${START_INFRA}" == "1" ]]; then
  docker compose up -d postgres redis
fi

docker compose up -d --no-deps --force-recreate "${APP_SERVICES[@]}"

if [[ "${ENABLE_TRANSLATION}" == "1" ]]; then
  docker compose --profile translation up -d --no-deps --force-recreate translation-worker
fi

docker compose ps
