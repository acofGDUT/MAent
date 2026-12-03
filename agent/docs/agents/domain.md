# Domain Docs

This repo uses a single-context domain-doc layout.

Before architecture, diagnosis, or TDD work, engineering skills should read:

- `CONTEXT.md` at the repo root, if present
- Relevant ADRs under `docs/adr/`, if present

If these files do not exist, proceed silently. They are created lazily when domain language or architecture decisions are clarified.

When output names a domain concept, prefer the vocabulary defined in `CONTEXT.md`. If an existing ADR conflicts with a proposed change, surface that conflict explicitly.
