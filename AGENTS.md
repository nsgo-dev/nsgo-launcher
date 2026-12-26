# NSGo Launcher

The desktop launcher for NSGo apps and games. Read [ARCHITECTURE.md](ARCHITECTURE.md) before coding.

## Principles

- Go only, without cgo; use `purego` or `syscall` for system APIs.
- Keep the launcher useful for every NSGo project: game-only features belong to the game workspace.
- Never import `nsgo-game` internals; add what is missing to its public packages or its `game` CLI.
- Files the launcher writes are versioned YAML with unknown fields refused and deterministic output.
- Every string a user sees has a Chinese and an English text.
- Tests use temporary directories, never the user's `launcher.yaml`, games folder or caches.

## Working with the user

- Use Conventional Commits.
- Depend on the latest `main` commit of `nsgo` and `nsgo-game` while developing.
- Pushing a `vX.Y.Z` tag publishes that release, so create one only when the user asks to publish that version. The request covers the release commit, tag and pushes; preparing a release or editing documents does not.
- A release commit, on `main` before its tag, sets `version` in `nsgo.yaml` and turns the changelog fragments into `CHANGELOG.md`; check it with `.github/scripts/release-meta.sh vX.Y.Z notes.md` before tagging.

## Verification

Run the check and test commands in [README Development](README.md#development), and review screenshots when a view changes.

## Documentation

- Update a document only when a fact its reader needs changes, and repair documents you touch instead of only appending.
- Avoid secondary labels and descriptions that restate a heading or value; let the layout explain.
- Write only what code and comments cannot show: purpose, boundaries and reasons, not names, fields, defaults or step-by-step behavior.
- Keep each document within its budget and trim it before handing off when it is over.
- Record user-visible outcomes as one-sentence bullets (≤120 characters) with references such as `(#12 by @alice)` in a kebab-case fragment under `changelog.d/`, never directly in `CHANGELOG.md`. At release time, rewrite `CHANGELOG.md` from the fragments as one flat section.
- Do not write roadmap files; track planned work in GitHub Issues.
- Keep `README.md` and `docs/readme/README.zh-CN.md` equivalent, and `docs/public/en` and `docs/public/zh` page for page; everything else, including code comments, is English.
- Keep documentation on the code branch and reconcile it during merges.
