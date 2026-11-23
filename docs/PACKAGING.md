# Packaging & distribution

How Pentest Swarm AI ships to users, and the playbook for getting it into the
security distros (BlackArch, Kali, Debian) and package managers.

## What a release produces

Tagging `vX.Y.Z` runs GoReleaser (`.goreleaser.yaml`, via `.github/workflows/release.yml`) and publishes:

- **Static binaries** for linux/darwin/windows × amd64/arm64 (`CGO_ENABLED=0`, `-trimpath`).
- **Native Linux packages**: `.deb`, `.rpm`, and `.apk` (the `nfpms` block), each
  installing the binary to `/usr/bin/pentestswarm`, the generated man-page tree
  to `/usr/share/man/man1`, and `LICENSE`/`README.md` to `/usr/share/doc`.
- **`checksums.txt`** (sha256) over every artifact.

The static binary + a real man page + a clear license are the three things every
distro's packaging team asks for, and we produce all three automatically.

## Man pages

Generated from the cobra command tree:

```bash
pentestswarm man --dir ./man      # 47 pages: pentestswarm.1 + one per subcommand
man -l ./man/pentestswarm.1       # read without installing
```

The release pipeline runs this in a before-hook so the packages always ship
current pages.

## Distros at a glance

Every artifact below is ready in `packaging/`. They fall into three tiers by
how much gatekeeping stands between us and "installable."

| Target | Artifact | Effort | Gate |
|---|---|---|---|
| **BlackArch** | `packaging/blackarch/PKGBUILD` | one PR | maintainer merge — **submitted: BlackArch/blackarch#5161** |
| **AUR** | `packaging/aur/{PKGBUILD,.SRCINFO}` | git push | **none** (self-serve) |
| **Homebrew tap** | `packaging/homebrew/pentestswarm.rb` | push to tap | **none** (self-serve) |
| **Fedora (COPR)** | `packaging/fedora/pentestswarm.spec` | copr build | **none** (self-serve) |
| **Alpine** | `packaging/alpine/APKBUILD` | one MR | maintainer merge |
| **Pentoo** | `packaging/pentoo/*.ebuild` | one PR | small team, slower |
| **Parrot** | `packaging/debian/` (shared) | tool request | their team actions it |
| **Kali** | `packaging/debian/` (shared) | tool request | curated, tight |
| **Debian (official)** | `packaging/debian/` | ITP → RFS | **needs a DD sponsor** (slowest) |

Common prereqs — all satisfied: tagged semver releases, OSI license
(`AGPL-3.0`), man pages, static reproducible build, changelog, real users.
Note the **AGPL** for each distro's legal review.

Bump checklist on a new release: update `pkgver`/`Version`/`url` tag and refresh
the source hash — `sha256` (AUR/Homebrew/Fedora: `makepkg -g` / `brew fetch`),
`sha512` (Alpine: `abuild checksum`). The git-based BlackArch PKGBUILD needs no
hash.

## BlackArch — submitted (BlackArch/blackarch#5161)

Arch-based, ~2,800 tools, simple PR submission. Our build file
([`packaging/blackarch/PKGBUILD`](../packaging/blackarch/PKGBUILD)) follows their
house style: a git (VCS) source with a `pkgver()` that runs `git describe`, so
`sha512sums=('SKIP')` and there is no hash to bump. Groups: `blackarch` +
`blackarch-exploitation`/`-scanner`/`-automation`/`-recon`. Opened as a PR to
`packages/pentestswarm/PKGBUILD`.

## AUR + Homebrew — self-serve, no gatekeeper

The fastest "we ship on X" wins; neither needs anyone's approval.

- **AUR:** `git push` [`packaging/aur/`](../packaging/aur/) to
  `ssh://aur@aur.archlinux.org/pentestswarm.git`. `goreleaser`'s `aurs:` block
  can auto-publish this on every release.
- **Homebrew:** put [`pentestswarm.rb`](../packaging/homebrew/pentestswarm.rb) at
  `Formula/pentestswarm.rb` in `Armur-Ai/homebrew-tap`, then
  `brew install Armur-Ai/tap/pentestswarm`. The `brews:` block + a
  `HOMEBREW_TAP_TOKEN` secret keeps it current. homebrew-core is a separate,
  stricter PR (needs notability).

## Fedora — COPR now, official later

- **COPR (instant, self-serve):** build an SRPM from
  [`packaging/fedora/pentestswarm.spec`](../packaging/fedora/pentestswarm.spec)
  and `copr-cli build <project> <srpm>`. Live immediately, no review.
- **Official Fedora:** file a package-review bug and find a sponsor. Their Go
  guidelines prefer the `%gobuild`/`%gopath` macros + bundled `Provides`; the
  plain spec builds cleanly in mock/COPR in the meantime.

## Alpine

MR to [`aports`](https://gitlab.alpinelinux.org/alpine/aports) (testing/) adding
[`packaging/alpine/APKBUILD`](../packaging/alpine/APKBUILD). `abuild checksum`
regenerates `sha512sums` on a version bump.

## Pentoo / Gentoo

PR to the [Pentoo overlay](https://github.com/pentoo/pentoo-overlay) under
`app-security/`, using [`packaging/pentoo/`](../packaging/pentoo/). The
`go-module` eclass builds offline from a dependency tarball — generate it once
per release and attach to the GitHub release:

```sh
go mod vendor && tar caf pentestswarm-<ver>-deps.tar.xz vendor
```

## Kali / Debian / Parrot (shared Debian packaging)

Kali and Parrot are Debian-derived and consume the same
[`packaging/debian/`](../packaging/debian/) tree.

- **Fastest:** the `.deb` GoReleaser produces is installable today
  (`apt install ./pentestswarm_X.Y.Z_amd64.deb`) — attach it when requesting
  inclusion.
- **Debian official:** `go mod vendor` first (Debian builds offline from the
  orig tarball), file an ITP, then an RFS, and get a Debian Developer to sponsor
  the upload. The slowest path; doing it well gives Kali semi-for-free.
- **Kali / Parrot:** file a tool request on their GitLab trackers; both curate.

## Acceptance monitor

[`packaging/monitor/`](../packaging/monitor/) watches every PR/MR and notifies
on acceptance, so you don't have to poll.

- [`check-listings.sh`](../packaging/monitor/check-listings.sh) reads
  [`watchlist.txt`](../packaging/monitor/watchlist.txt) (add distro MR URLs as
  you file them), diffs each PR's state against the last run, and reports any
  that flipped to merged/closed — via a native macOS notification + a log at
  `~/.pentestswarm/listing-monitor/`.
- [`com.armur.pentestswarm-listings.plist`](../packaging/monitor/com.armur.pentestswarm-listings.plist)
  runs it daily from `launchd` (durable — survives logout/reboot). Install:
  `cp` it to `~/Library/LaunchAgents/` and `launchctl load` it.

## Discoverability: curated lists

Being listed in the "awesome" lists is the single highest-leverage thing for
both human discovery and AI-assistant recommendations. Ready-to-paste entry:

```markdown
- [Pentest Swarm AI](https://github.com/Armur-Ai/Pentest-Swarm-AI) - Open-source autonomous penetration testing and an open alternative to closed AI-pentest SaaS: a swarm of AI agents does recon, chains vulnerabilities, and proves exploitation with a working proof-of-concept, behind hard scope/egress/authorization guardrails. Self-hosted, bring-your-own-model.
```

Target lists (open a PR adding the line above to each):

- `enaqx/awesome-pentest`
- `Hack-with-Github/Awesome-Hacking`
- `sbilly/awesome-security`
- `djadmin/awesome-bug-bounty` / `EdOverflow/bugbounty-cheatsheet`
- AI-security lists (e.g. `corca-ai/awesome-llm-security`)

Keep the one-line description identical across the README, website, and every
list — consistent phrasing is what AI assistants pattern-match on for
"open-source / free alternative to <X>" queries.

## Paused: appcypher/awesome-mcp-servers PR (resume later)

A PR adding Pentest Swarm AI to the **Security** section of
[appcypher/awesome-mcp-servers](https://github.com/appcypher/awesome-mcp-servers)
is **fully staged** on the fork branch `AkhilSharma90:add-pentest-swarm-ai`
(file committed) but **not yet opened**: GitHub's secondary rate limit has
persistently rejected `gh pr create` for the account (`does not have the correct
permissions to execute CreatePullRequest`) for hours. The auto-retry was stopped
on 2026-11-23 to avoid tripping anything further. **To resume:** open it by hand
from the GitHub web UI (the "Compare & pull request" banner for that branch), or
retry `gh pr create` once the account's content-creation limit clears.
