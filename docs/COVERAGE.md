# Coverage — tools, chains, playbooks & CVEs

What Pentest Swarm AI can do, in one place. The swarm orchestrates a **curated
arsenal of best-in-class tools** into **attack chains** — some composed by the
LLM at runtime, some run deterministically from verified playbooks — and proves
findings with external verification oracles.

> This is a living catalog; the authoritative source is always the code
> (`internal/tools/`, `chains/`, `playbooks/`, `internal/agent/recon/apiprofile_*`).

---

## 🧰 Tool arsenal (~38 integrated tools)

A deliberately curated set — quality over a Kali-wide dump. Each is a scope-checked
wrapper the swarm invokes as part of a chain. `pentestswarm install-tools` /
`pentestswarm doctor` manage them.

| Category | Tools |
|---|---|
| **Recon & discovery** | nmap, naabu, httpx, dnsx, subfinder, amass, katana, gau, whatweb, wafw00f |
| **Content discovery** | ffuf, feroxbuster, gobuster, arjun |
| **Web / API exploitation** | nuclei, sqlmap, dalfox, gxss, crlfuzz, dotdotpwn, nikto, jwt_tool, ysoserial |
| **CMS** | wpscan, droopescan |
| **Secrets** | gitleaks, trufflehog |
| **Cloud** | prowler, scoutsuite, cloudsplaining, pacu, checkov, kube_hunter |
| **AD / internal network** | crackmapexec, bloodhound |
| **TLS** | testssl |
| **Out-of-band (OOB)** | interactsh |
| **SAST** | semgrep |

## 🎯 Deterministic per-app playbooks (live-verified, no inference needed)

Step-for-step attack chains confirmed against live, intentionally-vulnerable
apps — they run reliably regardless of the model driving the swarm.

| App | Chains |
|---|---|
| **VAmPI** | unauth `/users/v1/_debug` password dump · BFLA cross-user password reset → account takeover · BOLA cross-user read · mass-assignment self-register-as-admin |
| **DVGA** (GraphQL) | `systemDiagnostics` RCE (default creds) · `systemDebug` command injection · introspection enabled |
| **OWASP NodeGoat** | `/allocations/:id` cross-user IDOR · server-side JS injection (`eval`) → RCE |

App *profiles* (fingerprints/endpoints, chains composed at runtime) also ship for
**crAPI, vAPI, Pixi, Hackazon**.

## 🧬 CVE-tied exploit chains (shipped default set)

Each is a fingerprint + **safe, non-weaponized** verify chain. More are pulled on
demand via `pentestswarm chain update` (remote registry).

| Chain | CVE(s) |
|---|---|
| Log4Shell (JNDI RCE) | CVE-2021-44228 |
| Spring4Shell | CVE-2022-22965 |
| Citrix Bleed (session hijack) | CVE-2023-4966 |
| Exchange ProxyShell | CVE-2021-34473, CVE-2021-34523, CVE-2021-31207 |
| Confluence OGNL RCE | CVE-2022-26134 |
| F5 BIG-IP iControl RCE | CVE-2022-1388 |
| FortiOS auth bypass | CVE-2022-40684 |
| Ivanti Connect Secure authbypass → RCE | CVE-2023-46805, CVE-2024-21887 |
| PAN-OS GlobalProtect RCE | CVE-2024-3400 |
| ConnectWise ScreenConnect authbypass → RCE | CVE-2024-1709, CVE-2024-1708 |
| MOVEit Transfer SQLi → RCE | CVE-2023-34362 |
| SonicWall SMA1000 SSRF → RCE | CVE-2026-83548, CVE-2026-83549 |
| Magento StyleSmuggler RCE | CVE-2026-75650 |

**Broad CVE coverage** beyond this curated set is delegated to **nuclei
templates** (the community CVE library, `-t cves/…`), kept current by nuclei.

## 📓 Tool-orchestration playbooks (named pipelines)

Run with `pentestswarm playbook run <name> --target …`:

`api-security` · `bug-bounty` · `ci-cd-security` · `cloud-exploitation` ·
`ctf-solver` · `external-asm` · `graphql-audit` · `internal-network` ·
`owasp-top10`

## 🐛 Vulnerability classes the swarm proves

BOLA/IDOR · broken function-level authorization (BFLA) · broken authentication &
JWT flaws · mass assignment · SSRF · SQL/NoSQL/command/template injection ·
excessive data exposure · XSS · path traversal / LFI · auth bypass ·
deserialization/object injection · secrets exposure · cloud & Kubernetes
misconfig · TLS/crypto weaknesses. (Expanding — see the roadmap.)

## ✅ How "proven" works

Findings are only badged **VERIFIED** when an external, non-LLM **oracle** proves
them against the live target — an out-of-band callback (interactsh), a
differential payload-vs-control response, a timing signal, or a redirect — not
because a model asserted it. Run with `--verify`. Generated PoCs self-verify
with `--run`.

---

*Authorized use only — see [RESPONSIBLE_USE.md](RESPONSIBLE_USE.md).*
