# Hackazon (rapid7) — practice target

Hackazon is a realistic vulnerable online store (PHP) with both an injectable
web shop (SQLi, XSS, CSRF on search/product/checkout) and a REST API under
`/api` carrying BOLA on cart/order/user resources. Project:
https://github.com/rapid7/hackazon (BSD).

Not a `--lab` one-command target. Upstream needs a full PHP+MySQL setup, and the
one widely-used pre-seeded community image (`mutzel/all-in-one-hackazon`) ships
an ancient **v1 Docker manifest that modern Docker — containerd 2.1+ — refuses
to pull** (`media type ...manifest.v1+prettyjws is no longer supported`), so it
can't be wired as a reliable `--lab` image. If you are on an older Docker that
still accepts v1 manifests, the pre-seeded image is the easiest way to run it;
otherwise build from the upstream repo. Recon fingerprints the REST API via
`internal/agent/recon/apiprofile_hackazon.go`.

```sh
# NOTE: requires a Docker old enough to pull v1 manifests (pre-containerd-2.1).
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
