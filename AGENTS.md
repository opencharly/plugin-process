# AGENTS.md — plugin-process

Standalone plugin repo for the `process` capability (`verb:process`). The plugin
is a Go module at `candy/plugin-process/` (module path
`github.com/opencharly/plugin-process/candy/plugin-process`); the root
`charly.yml` only declares `discover: candy` so the repo is a project and its
candy is scanned.

Canonical files:

- `candy/plugin-process/charly.yml` — the `plugin-process:` candy entity
  (`plugin:` block, `plan:` check).
- `candy/plugin-process/plugin.go` — the `verb` implementation (`RunVerb` via
  `sdk/kit.CheckContext`), `NewCheckVerb()`, `NewMeta()`, `NewServer()` for the
  fetched placement.
- `candy/plugin-process/cmd/serve/main.go` — the out-of-process entrypoint
  (`transport.Main`).
- `candy/plugin-process/schema/process.cue` — the self-contained `#ProcessInput`.
- `.github/workflows/tag-on-merge.yml` — the CalVer tag at every merge commit.
- `README.md` — user overview only; never agent guidance.

## Load these skills first (R0)

- `/charly-internals:plugin` — the plugin authoring reference: the `plugin:`
  block, the unified Provider model, the per-plugin CUE-schema contract,
  placement. Load before touching the provider or schema.
- `/charly-check:check` — the declarative check-verb surface the `process:` verb
  is authored through.
- `/charly-internals:git-workflow` — before any git/PR action.

## Build / validate / test

- `go build ./...` in `candy/plugin-process/` — compile the plugin module.
- `go test ./...` in `candy/plugin-process/` — the plugin's Go tests.
- `charly box validate` at the repo root — the structural check (the candy +
  `plugin:` block, CUE schema).
- The merge gate is the **org-wide** `charly/pr-validator` (required check
  `validate / validate`, defined in `opencharly/.github`); this repo has **no**
  per-repo candy gate.
- The live bed is `check-plugin-process-verb` in the root `charly.yml`: a `disposable: true`
  local deploy that runs the verb through `${CHARLY_BIN}` on the host.

## Modify this repo

- Edit the `plugin-process:` candy entity, the Go source, and
  `schema/process.cue` **together** — the schema is the single source for the
  `params/` struct, so a field change not mirrored in the schema desyncs the
  generated types.
- The plugin is a kit check verb (`kit.CheckVerbProvider` on the live check
  engine); charly registers it in-process from `compiled_plugins:`, and
  `cmd/serve` serves the same server out-of-process through `sdk.NewCheckRow`
  (D-PROTO-3).

## Landing

- PR-only. Every change lands through a pull request; the org-required
  `charly/pr-validator` validates the diff and body and arms native auto-merge on
  PASS. Direct pushes to `main` are blocked.
- History is `git log`: one squash commit per PR, whose message is the PR title and
  body, at its CalVer tag.
- The authoritative rulebook is the umbrella `AGENTS.md` in
  `opencharly/opencharly` and `charly/AGENTS.md` in the charly repo. Do not
  restate its rules here.
