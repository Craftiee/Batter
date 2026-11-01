# Responsible Use & Authorized-Use Policy

> **Read this before you run Pentest Swarm AI against anything.**
>
> Pentest Swarm AI is an **autonomous offensive security tool**. It performs
> real reconnaissance, real exploitation, and (with `--verify`) sends real
> attack traffic to prove vulnerabilities against a **live** target. Used
> correctly it is a force multiplier for authorized security work. Used against
> systems you do not own or have permission to test, it is a **crime** — and in
> many jurisdictions a serious one.
>
> By downloading, installing, or running this software you agree to the terms
> below. If you do not agree, do not use it.

---

## 1. Authorized use only

You may use this tool **only** against:

- Systems you **own**, or
- Systems for which you hold **explicit, written authorization** to perform
  security testing, within an **agreed scope** and an **agreed time window**
  (e.g. a signed pentest engagement, an in-scope bug-bounty program, a CTF you
  are a participant in, or your own lab).

"The target is on the internet" is **not** authorization. "I found a bug bounty
logo" is **not** authorization — you must be inside the program's stated scope
and rules of engagement. When in doubt, you do not have permission.

## 2. Prohibited uses

Do **not** use this tool to:

- Access, scan, exploit, disrupt, or exfiltrate data from any system you are not
  explicitly authorized to test.
- Test infrastructure, accounts, or data belonging to third parties, even
  "just to check," even if the target is "probably vulnerable."
- Conduct denial-of-service, destructive, or data-altering actions outside an
  explicitly authorized destructive-testing engagement.
- Evade, disable, or defeat security controls for any purpose other than an
  authorized assessment.
- Process or retain other people's personal data beyond what your authorization
  and applicable privacy law permit.

Autonomy does not dilute responsibility: **you are accountable for everything
the swarm does on your behalf**, exactly as if you had typed every command.

## 3. Your legal responsibilities

You are **solely responsible** for ensuring your use is lawful where you operate
and where the target is located. Unauthorized access to computer systems is
prohibited by, among others:

- **United States** — Computer Fraud and Abuse Act (CFAA), 18 U.S.C. § 1030.
- **United Kingdom** — Computer Misuse Act 1990.
- **European Union** — the Directive on attacks against information systems
  (2013/40/EU), national implementations, and the **GDPR** for any personal
  data touched.
- Equivalent computer-crime and data-protection laws in essentially every
  other jurisdiction.

Getting written authorization, staying inside scope, and handling any data you
encounter lawfully is **your** obligation, not the tool's.

## 4. How the tool helps you stay inside the lines

Pentest Swarm AI ships safety controls — but they are a safety net, not a
substitute for authorization:

- **Fail-closed scope enforcement.** Every tool invocation and every exploit
  command is validated against your `--scope` allow-list *before* it runs
  (`internal/scope`). An empty scope is rejected; an out-of-scope host or IP is
  blocked, not warned. Every check is logged so an audit trail can prove each
  action was scope-checked.
- **Authorization gate.** Before the swarm attacks a real target, you must
  affirm — once — that you are authorized and accept these terms. The
  affirmation is recorded locally (`~/.pentestswarm/authorization.json`) with a
  timestamp. Bundled legal targets (`--lab`) and the offline `--demo` are exempt
  by construction. In non-interactive/CI use the gate **fails closed** unless you
  explicitly pass `--authorized` or set `PENTESTSWARM_AUTHORIZED=1`.
- **Dry-run and safe mode.** `--dry-run` plans without sending exploitation
  traffic; safe mode holds back the spicier primitives. Use them when you are
  unsure.
- **Active-defense / interception boundaries.** Deception, callback, and
  content-manipulation techniques are research-only and must never be aimed at
  third parties. See `docs/ACTIVE_DEFENSE_BOUNDARIES.md` where applicable.
- **Local-first.** The tool runs on your machine; your findings and target data
  stay in your environment unless you choose to send them somewhere (e.g. a
  hosted LLM provider — pick a local model to keep everything on-box).

**None of these controls can authorize you.** Only the system owner can.

## 5. Data you encounter

A real assessment will surface other people's data — credentials, PII, tokens,
internal documents. You must:

- Access only what is necessary to demonstrate impact.
- Not retain, copy, or transmit it beyond what your engagement and privacy law
  allow.
- Report sensitive exposure to the owner promptly and delete your copies when
  the engagement ends.

## 6. Responsible disclosure

If you find a vulnerability **in Pentest Swarm AI itself**, please report it
privately per [`SECURITY.md`](../SECURITY.md) rather than disclosing it publicly.

If you find a vulnerability in a target **during authorized testing**, follow the
program's or owner's disclosure process.

## 7. Dual-use & defenders

This is a dual-use tool. The same capabilities that prove an exploit also help
defenders understand and close attack paths. We encourage defensive use —
validating your own systems, exercising detection and response, and turning
proven attack chains into detections.

## 8. No warranty, no liability

This software is provided **"AS IS"**, without warranty of any kind, express or
implied. To the maximum extent permitted by law, the authors and contributors
accept **no liability** for any damage, loss, legal consequence, or misuse
arising from its use. **All legal responsibility rests with you, the user.**

## 9. Acceptance

Running the tool against a real target records your acceptance of these terms
(the authorization gate above). Using this software means you have read,
understood, and agreed to this policy.

---

*Questions about authorized use, scope, or an engagement? Open an issue or reach
the maintainers before you run anything you're unsure about. When in doubt,
don't.*
