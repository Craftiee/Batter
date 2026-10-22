# Tiredful API — practice target

Tiredful is an intentionally-vulnerable REST API (Django REST Framework) built
to teach API flaws: Insecure Direct Object Reference (BOLA/IDOR), information
disclosure, broken access control, request throttling, SQL injection (SQLite),
XSS, and JWT-based scenarios. API routes live under `/api/v1/`. Project:
https://github.com/payatu/Tiredful-API (MIT).

Not a `--lab` one-command target (builds from source). Recon reaches it via the
crawl plus any DRF schema/Swagger it exposes (auto-discovered). Run it, then
scan:

```sh
git clone https://github.com/payatu/Tiredful-API
cd Tiredful-API
docker build -t tiredful . && docker run -d --name tiredful -p 127.0.0.1:8000:8000 tiredful
until curl -sf http://localhost:8000/ >/dev/null; do sleep 3; done

pentestswarm scan http://localhost:8000 --scope 127.0.0.1/32,localhost --swarm --verify --follow

docker rm -f tiredful
```

The app's web UI (at `/`) documents each challenge and its `/api/v1/...`
endpoint; the headline flaw is IDOR on resource-by-id routes. Obtain a token
via the app's token flow, then replay other users' resource ids.
