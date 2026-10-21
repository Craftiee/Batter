# Hackazon (rapid7) — practice target

Hackazon is a realistic vulnerable online store (PHP) with both an injectable
web shop (SQLi, XSS, CSRF on search/product/checkout) and a REST API under
`/api` carrying BOLA on cart/order/user resources. Project:
https://github.com/rapid7/hackazon (BSD).

Not a `--lab` one-command target (upstream needs a full PHP+MySQL setup). The
widely-used pre-seeded community image is the easiest way to run it; recon
fingerprints the REST API via `internal/agent/recon/apiprofile_hackazon.go`.

```sh
docker run -d --name hackazon -p 127.0.0.1:8083:80 mutzel/all-in-one-hackazon:postinstall
until curl -sf http://localhost:8083/ >/dev/null; do sleep 3; done

pentestswarm scan http://localhost:8083 --scope 127.0.0.1/32,localhost --swarm --verify --follow

docker rm -f hackazon
```

REST API lives under `http://localhost:8083/api/...`. Headline API flaws:
BOLA on `/api/cart/{cart_id}`, `/api/order/{order_id}`, and `/api/user/{user_id}`;
auth via `GET /api/auth` (HTTP Basic → token). The web shop's search/product
params are SQL-injection candidates for the sqlmap + timing/differential --verify
path.
