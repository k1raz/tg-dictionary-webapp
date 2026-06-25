#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

PROD_HOST="${PROD_HOST:-}"
PROD_USER="${PROD_USER:-root}"
PROD_DIR="${PROD_DIR:-/opt/dictionary-tg}"
DOMAIN="${DOMAIN:-dinly.lol}"
ENABLE_TRANSLATION="${ENABLE_TRANSLATION:-1}"

cd "${ROOT_DIR}"

if [[ ! -f .env ]]; then
  echo "Missing .env in project root." >&2
  exit 1
fi

rsync -az --delete \
  --exclude ".git" \
  --exclude ".idea" \
  --exclude "frontend/node_modules" \
  ./ "${PROD_USER}@${PROD_HOST}:${PROD_DIR}/"

ssh "${PROD_USER}@${PROD_HOST}" \
  "cd '${PROD_DIR}' && chmod +x deploy/deploy.sh && DOMAIN='${DOMAIN}' ENABLE_TRANSLATION='${ENABLE_TRANSLATION}' ./deploy/deploy.sh"
