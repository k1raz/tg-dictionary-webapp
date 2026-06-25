# Deploy

Минимальный single-host деплой:

1. Настрой DNS `A` record домена на IP сервера.
2. Создай `.env` в корне проекта на сервере:

```env
TELEGRAM_BOT_TOKEN=...
POSTGRES_PASSWORD=...
OPENAI_API_KEY=...
API_PORT=8080
```

3. Первичная настройка сервера:

```bash
sudo DOMAIN=example.com EMAIL=admin@example.com ./deploy/setup-server.sh
```

4. Деплой приложения:

```bash
DOMAIN=example.com ./deploy/deploy.sh
```

Что делает setup:

- устанавливает Docker, Nginx, Certbot и UFW;
- публикует только SSH, HTTP и HTTPS;
- не публикует Postgres/Redis;
- настраивает Nginx: `/api/*` проксируется в Go API, остальное отдается из frontend build;
- выпускает HTTPS-сертификат через Certbot;
- отключает password-login по SSH только если на сервере найден `authorized_keys`.

Для translation worker:

```bash
DOMAIN=example.com ENABLE_TRANSLATION=1 ./deploy/deploy.sh
```
