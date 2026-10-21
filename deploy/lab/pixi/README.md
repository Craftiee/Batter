# Pixi (DevSlop) — practice target

Pixi is a MongoDB-backed vulnerable API + SPA from the DevSlop project: NoSQL
auth bypass, mass assignment of `is_admin`, BFLA admin routes, BOLA, broken
ownership on picture deletes, and a JWT that embeds the user's password.
Project: https://github.com/DevSlop/Pixi (MIT).

It is **not** a `--lab` one-command target because the app builds from source
(no official prebuilt app image). Run it from the upstream repo, then scan the
API — recon fingerprints Pixi via `internal/agent/recon/apiprofile_pixi.go` and
emits its `/api/*` surface.

```sh
git clone https://github.com/DevSlop/Pixi
cd Pixi
docker compose up -d           # builds app (frontend :8000, API :8090), mongo
until curl -sf http://localhost:8090/api/pictures >/dev/null; do sleep 3; done

pentestswarm scan http://localhost:8090 --scope 127.0.0.1/32,localhost --swarm --verify --follow

docker compose down -v
```

The API is served at `http://localhost:8090/api/...`; scan that base. Login and
register use the body fields **`user`** and **`pass`** (not email/password), and
register accepts an `is_admin` field (the mass-assignment flaw).
