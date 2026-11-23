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

## BlackArch (start here — the easiest win)

BlackArch is Arch-based with ~2,800 tools and a simple PR-based submission. Our
static Go binary makes the `PKGBUILD` trivial.

1. The build file lives at [`packaging/blackarch/PKGBUILD`](../packaging/blackarch/PKGBUILD).
2. Before submitting: set `pkgver` to the released tag and replace the `SKIP`
   `sha256sums` with the real tarball hash (`makepkg -g`).
3. Open a PR against <https://github.com/BlackArch/blackarch> adding it at
   `packages/pentestswarm/PKGBUILD`. Keep the mandatory `blackarch` group plus
   the category groups (`blackarch-exploitation`, `-scanner`, `-automation`,
   `-recon`).

## Kali / Debian

Kali inherits most tools from Debian packaging. Two routes:

- **Fastest:** the `.deb` GoReleaser already produces is installable today
  (`apt install ./pentestswarm_X.Y.Z_amd64.deb`) and is what you attach when
  requesting inclusion.
- **Official inclusion:** file a Kali tool request (their GitLab `kali-tools`
  tracker) and/or an Intent-To-Package (ITP) with Debian. They want: tagged
  semver releases, an OSI-approved license, a man page, a reproducible build,
  and evidence of active maintenance + real users — all of which we have. A Go
  static binary avoids the Python dependency problems that stall most tools.

Prereqs we already satisfy: tagged releases, `AGPL-3.0`, man pages, static
build, changelog. (Note the AGPL license for distro legal review.)

## Homebrew (macOS/Linux)

The `brews:` block in `.goreleaser.yaml` is ready; uncomment it and add a
`HOMEBREW_TAP_TOKEN` secret to push the formula to `Armur-Ai/homebrew-tap` on
each release. Until then the raw binaries in each release work with a manual
formula.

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
