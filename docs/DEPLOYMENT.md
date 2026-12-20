# Linux VPS deployment

This is a deployment guide; the project has not been deployed to a VPS as part of this work.

## 1. Prepare the host

Use a supported Linux server with Docker Engine and the Docker Compose plugin. Enable Docker at boot and allow inbound traffic only to SSH and the HTTPS reverse proxy (usually ports 22, 80, and 443). Install Docker using the official instructions for the selected Linux distribution.

Place the project in an application directory, for example `/opt/edumatch`, and keep backups outside that directory. The Compose file binds PostgreSQL, Redis, API, and frontend to `127.0.0.1`; a reverse proxy on the host can reach the web services while the database and cache stay private.

## 2. Configure production secrets and URLs

Copy `.env.example` to `.env` and edit it on the server. Generate URL-safe random secrets, for example with `openssl rand -hex 32`. Keep `.env` readable only by the deployment account (`chmod 600 .env`) and do not commit it.

Set at least these values:

```dotenv
APP_ENV=production
POSTGRES_PASSWORD=<unique-random-hex-value>
JWT_SECRET=<unique-random-value-at-least-32-characters>
FRONTEND_URL=https://app.example.edu
CORS_ORIGINS=https://app.example.edu
API_BASE_URL=https://api.example.edu
NEXT_PUBLIC_API_URL=https://api.example.edu/api/v1
NEXT_PUBLIC_WS_URL=wss://api.example.edu/ws
```

Set DNS records for both hostnames to the VPS. If Telegram is enabled, set `TELEGRAM_BOT_TOKEN` and `TELEGRAM_BOT_USERNAME` in `.env` as well.

## 3. Start and verify services

```bash
sudo systemctl enable --now docker
docker compose up --build -d
docker compose ps
docker compose logs --tail=100 backend frontend
```

Compose health checks gate service startup. Containers use `restart: unless-stopped`, so Docker restarts them after a process or host restart. To enable Telegram delivery, configure the bot credentials and start the profile:

```bash
docker compose --profile telegram up --build -d
```

The first API start applies the GORM schema migration and records its version in PostgreSQL. Confirm the API health endpoint from the host with `curl http://127.0.0.1:8080/health`.

## 4. Put HTTPS in front of the app

Run a host reverse proxy such as Caddy or Nginx on ports 80 and 443. For Caddy, a minimal site configuration is:

```caddyfile
app.example.edu {
    reverse_proxy 127.0.0.1:3000
}

api.example.edu {
    reverse_proxy 127.0.0.1:8080
}
```

Configure the proxy to obtain and renew TLS certificates. WebSocket upgrades for `/ws` must pass through to the API. The frontend build-time `NEXT_PUBLIC_API_URL` and `NEXT_PUBLIC_WS_URL` values must use the public HTTPS and WSS hostnames.

## 5. Back up and update

Create and protect a PostgreSQL dump before upgrades:

```bash
mkdir -p backups
docker compose exec -T postgres pg_dump -U edumatch edumatch > "backups/edumatch-$(date +%F).sql"
chmod 600 backups/*.sql
```

Back up the named `uploads` volume too if avatars must be retained. Keep database backups off the VPS and test restores periodically. To update, take a backup, deploy the reviewed source, then run `docker compose up --build -d` and check health/logs. Do not use `docker compose down -v` when you need to preserve database, Redis, or upload volumes.
