# Distro inclusion request text (owner submits these)

Pentest Swarm AI already has packaging for AUR, Homebrew, Alpine, Debian, Fedora,
Pentoo and BlackArch (see the subdirs here + docs/PACKAGING.md). Kali and Parrot
are Debian-derived and consume the `packaging/debian/` tree. Below is ready-to-
paste request text — **each submission is an owner action.**

## Kali Linux (tool package request)
Submit at: https://gitlab.com/kalilinux/tools (or the kali-bugs tracker).

> **Tool:** Pentest Swarm AI (`pentestswarm`)
> **Homepage:** https://github.com/Armur-Ai/Pentest-Swarm-AI
> **License:** AGPL-3.0
> **Description:** Open-source autonomous penetration-testing framework — a swarm
> of AI agents runs recon, chains vulnerabilities, and proves exploitation with a
> working proof-of-concept, behind fail-closed scope/egress/authorization
> guardrails. Self-hosted, model-agnostic, written in Go (single static binary).
> **Packaging:** a maintained `debian/` tree exists upstream
> (packaging/debian/); tagged semver releases, man pages, reproducible static
> build, changelog — all Kali packaging prerequisites are met. A Go static binary
> avoids the Python dependency problems that stall most tools.
> **Category:** exploitation / vulnerability analysis / automation.

## Parrot OS (tool request)
Submit via the Parrot team's GitLab / tool-request channel.

> Same description + packaging as Kali above (Parrot is Debian-derived and uses
> the same `packaging/debian/` tree). Suggested category: pentesting / automation.

## Notes
- Debian proper (ITP → RFS → DD sponsor) is the slowest path; doing it well gives
  Kali semi-for-free. See docs/PACKAGING.md.
- Fedora COPR and AUR/Homebrew are self-serve (no request needed).
