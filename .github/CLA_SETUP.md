# CLA Assistant — activation checklist (human-performed)

Selected service: **hosted [cla-assistant.io](https://cla-assistant.io/)**.
Do **not** add the archived `contributor-assistant/github-action`. Do **not**
invent a `.github` YAML that claims to configure the hosted service — the hosted
service is configured in its own dashboard, not by a repo file.

This checklist is **not yet executed.** Each step below is a human action; none
of it has been performed by automation.

> **Interim protection is already live without this.** The project is protected
> between the free and commercial editions right now by: inbound-AGPL + required
> DCO sign-offs, the arm's-length boundary (the commercial product runs the
> unmodified core — it does not incorporate contributor code), and confirmed
> founder ownership of the core. CLA signature collection below is an
> *optionality* upgrade (so future contributions can also go into the proprietary
> edition); it is gated on counsel approval and is **not** the thing protecting
> the separation. Install the **DCO App** now (step 8) even before the CLA is
> activated, so DCO enforcement is live.

1. Obtain **written approval** of the final individual CLA, the corporate form,
   the contracting legal entity, the effective date, and the contributor
   privacy disclosure.
2. **Freeze** the approved individual CLA text and record its **SHA-256**.
3. Publish that exact agreement in a **company-controlled GitHub Gist**.
4. Connect the Gist and this repository through **hosted CLA Assistant**.
5. Record the **Gist revision**, the **agreement version**, and the **actual
   emitted check name** (do not guess the check name).
6. Configure signer fields for **legal name, contact email, and rights-owner
   identity** using the service's documented metadata mechanism.
7. Store corporate signatures and authority evidence **separately** (company
   legal records); verify **each listed employee's** coverage. Do not infer
   corporate clearance from a bot pass.
8. Install/configure the **DCO GitHub App** for this repository
   (see `.github/dco.yml`).
9. Require the **observed** CLA and DCO checks **plus** a maintainer approval in
   branch protection. **Dismiss stale approvals** after changes. Do not invent
   check names.
10. **Test** these cases before activating: unsigned, signed, multiple-author,
    employer-owned, missing sign-off, and amended-PR.
11. Publish the approved **effective date** and remove pending/draft banners
    **only** from documents actually approved for use.
12. **Export** signature records regularly and before releases into the
    company's access-controlled legal records, preserving agreement text and
    version.

**Member exemptions:** do not blanket-exempt organization members or import
unsigned humans as signers. A corporate email address is not an automatic
exception. Document any narrowly approved bot exception and its
provenance-review procedure.

**Branch protection / auth actions** (GitHub settings the human performs; not
done here): installing the apps, authorizing the hosted service, and editing
branch-protection required checks.
