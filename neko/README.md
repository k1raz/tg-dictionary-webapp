# Neko + Python Automation

This is an isolated Neko runtime for a human-visible Chromium session plus Python automation through CDP.

Architecture:

```txt
external browser -> Neko UI :8080
                         |
                         | same Chromium process
                         v
Python sidecar -> 127.0.0.1:9222
```

The CDP port is not published to the host. The `automation` service shares the Neko network namespace and connects to `127.0.0.1:9222` from inside Docker.

## Files

- `docker-compose.yml` starts Neko and the optional Python automation sidecar.
- `supervisord.chromium.conf` overrides Chromium startup and enables CDP on localhost.
- `members.json` is the file-backed Neko member store.
- `sessions/` is the file-backed Neko session store.
- `scripts/` is where Python automation scripts live.
- `requirements.txt` contains Python dependencies for automation scripts.

## Start Neko

```bash
cd neko
cp .env.example .env
docker compose up -d neko
```

Open `http://localhost:8080`.

## Run a Python script

```bash
cd neko
docker compose run --rm automation
```

To run another script from `scripts/`:

```bash
cd neko
NEKO_SCRIPT=/workspace/scripts/my_script.py docker compose run --rm automation
```

## Auth and sessions

Neko uses the file member provider:

- members file: `/opt/neko/members.json`
- sessions file: `/opt/neko/sessions/sessions.json`
- API token: `NEKO_SESSION_API_TOKEN`

`members.json` starts empty. Add users through the Neko API or edit the file with the documented member format.

## Production boundary

Publish only the Neko HTTP/WebRTC ports through a reverse proxy/firewall. Do not publish `9222`; it gives full browser control.
