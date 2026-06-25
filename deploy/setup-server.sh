#!/usr/bin/env bash
set -euo pipefail

DOMAIN="${DOMAIN:-}"
EMAIL="${EMAIL:-}"
APP_PORT="${APP_PORT:-8080}"
WEB_ROOT="${WEB_ROOT:-/var/www/dictionary-tg}"
APP_USER="${SUDO_USER:-${USER}}"

if [[ "${EUID}" -ne 0 ]]; then
  echo "Run as root: sudo DOMAIN=example.com EMAIL=admin@example.com $0" >&2
  exit 1
fi

if [[ -z "${DOMAIN}" || -z "${EMAIL}" ]]; then
  echo "Required env: DOMAIN and EMAIL" >&2
  exit 1
fi

export DEBIAN_FRONTEND=noninteractive

apt-get update
apt-get install -y \
  ca-certificates \
  curl \
  ufw \
  nginx \
  certbot \
  python3-certbot-nginx \
  docker.io \
  docker-compose-plugin

systemctl enable --now docker
systemctl enable --now nginx

if id "${APP_USER}" >/dev/null 2>&1; then
  usermod -aG docker "${APP_USER}" || true
fi

mkdir -p "${WEB_ROOT}"
chown -R "${APP_USER}:${APP_USER}" "${WEB_ROOT}" 2>/dev/null || true

cat >"/etc/nginx/sites-available/${DOMAIN}" <<NGINX
server {
    listen 80;
    listen [::]:80;
    server_name ${DOMAIN};

    root ${WEB_ROOT};
    index index.html;

    client_max_body_size 20m;

    location /api/ {
        proxy_pass http://127.0.0.1:${APP_PORT};
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
    }

    location / {
        try_files \$uri \$uri/ /index.html;
    }
}
NGINX

ln -sfn "/etc/nginx/sites-available/${DOMAIN}" "/etc/nginx/sites-enabled/${DOMAIN}"
rm -f /etc/nginx/sites-enabled/default
nginx -t
systemctl reload nginx

ufw default deny incoming
ufw default allow outgoing
ufw allow OpenSSH
ufw allow "Nginx Full"
ufw --force enable

ssh_user_home="$(getent passwd "${APP_USER}" | cut -d: -f6 || true)"
authorized_keys=""
if [[ -n "${ssh_user_home}" && -f "${ssh_user_home}/.ssh/authorized_keys" ]]; then
  authorized_keys="${ssh_user_home}/.ssh/authorized_keys"
elif [[ -f /root/.ssh/authorized_keys ]]; then
  authorized_keys="/root/.ssh/authorized_keys"
fi

if [[ -n "${authorized_keys}" || "${FORCE_SSH_HARDENING:-0}" == "1" ]]; then
  cat >/etc/ssh/sshd_config.d/99-dictionary-tg-hardening.conf <<'SSH'
PubkeyAuthentication yes
PasswordAuthentication no
KbdInteractiveAuthentication no
ChallengeResponseAuthentication no
PermitRootLogin prohibit-password
X11Forwarding no
SSH
  sshd -t
  systemctl reload ssh || systemctl reload sshd
else
  echo "Skipping SSH password hardening: no authorized_keys found for ${APP_USER} or root." >&2
  echo "Add an SSH key, then rerun with FORCE_SSH_HARDENING=1 if needed." >&2
fi

certbot --nginx \
  --non-interactive \
  --agree-tos \
  --email "${EMAIL}" \
  --redirect \
  -d "${DOMAIN}"

systemctl reload nginx

echo "Server setup completed for https://${DOMAIN}"
