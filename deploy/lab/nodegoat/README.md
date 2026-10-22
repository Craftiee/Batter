# OWASP NodeGoat — practice target

NodeGoat is OWASP's intentionally-vulnerable Express/MongoDB app demonstrating
the OWASP Top 10 in Node. Project: https://github.com/OWASP/NodeGoat (Apache-2.0).

Not a `--lab` one-command target (it builds from source and needs MongoDB), but
recon fingerprints it via `internal/agent/recon/apiprofile_nodegoat.go` and
emits its flawed routes. Run it from the upstream repo, then scan:

```sh
git clone https://github.com/OWASP/NodeGoat
cd NodeGoat
docker compose up -d            # builds node app + mongo; app on :4000
until curl -sf http://localhost:4000/login >/dev/null; do sleep 3; done

pentestswarm scan http://localhost:4000 --scope 127.0.0.1/32,localhost --swarm --verify --follow

docker compose down -v
```

NodeGoat is **cookie-session** based (no bearer token): login sets `connect.sid`.
Headline flaws the profile points at: IDOR on `/allocations/:userId`, server-side
JS injection on `/contributions` (eval), open redirect / SSRF on `/learn?url=`,
and stored XSS on `/profile` and `/memos`.
