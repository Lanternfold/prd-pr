# PRD→PR

PRD→PR is a local engineering orchestrator. Its **primary input is a PRD**. The normal workflow is:

```bash
prdpr path/to/PRD.md
```

The engine validates that PRD, creates or locates a project, and drives implementation through a phase graph until the work is verified and delivered. You do not need to run a separate validation command first.

The Go engine is the source of truth. Cursor is an implementation actor. Cursor saying “done” is not verification.

```text
PRD path
→ validate
→ resolve intended product
→ bootstrap if missing, or continue if it exists
→ graph
→ implement
→ verify
→ PR / review / merge
→ repair
→ deliver
→ runtime
```

## Status

This repository is a working V1. Capabilities are not equally complete. See [docs/PHASES.md](docs/PHASES.md) for P0–P13 status (`IMPLEMENTED`, `PARTIAL`, `PLANNED`, `OUT OF SCOPE`).

Default tests do not call paid LLM APIs or live Cursor.

## Install

**Normal users (primary path).** Current published release: **[v0.1.1](https://github.com/Lanternfold/prd-pr/releases/tag/v0.1.1)**.

```bash
go install github.com/lanternfold/prd-pr/cmd/prdpr@v0.1.1
prdpr version   # 0.1.1
prdpr doctor
```

`go install` puts `prdpr` in `$GOBIN` if set, otherwise `$GOPATH/bin` (default `$HOME/go/bin`). Add that directory to `PATH` if the shell cannot find `prdpr`.

GitHub Release binaries are also supported. Download the artifact for your OS/architecture, verify it against `prdpr_0.1.1_checksums.txt`, and install it as `prdpr` on `PATH`. Full steps: [docs/USER_GUIDE.md](docs/USER_GUIDE.md#installation-and-setup).

**From source (contributors / developers):**

Requires [Go](https://go.dev/dl/) (version in `go.mod`) and Git.

```bash
git clone https://github.com/lanternfold/prd-pr
cd prd-pr
go install ./cmd/prdpr
```

A checkout install (`go install ./cmd/prdpr`) reports version `dev`. A tagged module install (`go install github.com/lanternfold/prd-pr/cmd/prdpr@v0.1.1`) and GitHub Release binaries report `0.1.1`.

**Local contributor binary** (does not install to `PATH`):

```bash
git clone https://github.com/lanternfold/prd-pr
cd prd-pr
go test ./...
go build -o dist/prdpr ./cmd/prdpr
./dist/prdpr doctor
```

See [docs/DEVELOPER_GUIDE.md](docs/DEVELOPER_GUIDE.md). The Cursor plugin does **not** use `dist/prdpr`; it requires `prdpr` on `PATH`.

## Quick start

1. Install so `prdpr` is on your `PATH` (released **v0.1.1** for normal users; see above).
2. Check the environment:

```bash
prdpr doctor
```

`doctor` reports OS, architecture, Go, Git, Cursor editor, Cursor Agent, and GitHub CLI. Missing Git is an error. Missing Cursor or `gh` is informational.

3. Write a PRD. See [docs/PRD_AUTHORING_CONTRACT.md](docs/PRD_AUTHORING_CONTRACT.md).
4. Run the product:

```bash
prdpr path/to/PRD.md
```

That is the intended entry point: a **PRD path**. The engine contract-validates the PRD, resolves the intended product/repository, bootstraps a Studio project when the target does not exist, or **continues** an existing intended product. It then prepares the next READY phase.

`/prdpr` and `prdpr prepare` do not refuse solely because a repository already exists. They distinguish:

- **new product bootstrap** — target does not exist; create it, then continue the pipeline
- **existing product continuation** — inspect current state, apply the PRD as an update, do not create a second project
- **protected orchestrator repository** — ordinary execution against `prd-pr` is refused
- **explicitly authorized self-development** — `Execution mode: SELF_DEVELOPMENT` plus `--self-development` uses the dedicated path

If target identity is ambiguous or the existing repository does not match the PRD, the engine asks a human instead of guessing.

Optional explicit validation (no project mutation; useful when authoring or debugging a PRD):

```bash
prdpr validate-prd path/to/PRD.md
```

Interactive Cursor: install released `prdpr` on `PATH`, load the thin plugin in [prdpr-cursor/](prdpr-cursor/README.md), then run `/prdpr`. That is the **plugin-first** path. **CLI-first** is `prdpr path/to/PRD.md` in a shell, then open `product_root` and implement the packet (or `/prdpr` there). Headless: `prdpr phase` (uses `cursor-agent`). Do not mix interactive and headless paths in one session. `validate-prd` is optional.

Full walkthrough: [docs/USER_GUIDE.md](docs/USER_GUIDE.md).

## Documentation

| Audience | Start here |
|---|---|
| New user | [docs/USER_GUIDE.md](docs/USER_GUIDE.md) |
| Contributor / developer | [docs/DEVELOPER_GUIDE.md](docs/DEVELOPER_GUIDE.md) |
| Cursor | [docs/CURSOR.md](docs/CURSOR.md) |
| Git/GitHub | [docs/GIT_GITHUB.md](docs/GIT_GITHUB.md) |
| Security reporting | [SECURITY.md](SECURITY.md) |
| CLI commands | [docs/CLI.md](docs/CLI.md) |
| How it actually works | [docs/FLOW.md](docs/FLOW.md) |
| Docs index | [docs/README.md](docs/README.md) |

Design intent and accepted ADRs remain in [ARCHITECTURE.md](ARCHITECTURE.md) and [ADR/](ADR/). That document is not a substitute for the implemented flow in `docs/FLOW.md`.

## Security

Report undisclosed vulnerabilities privately. See [SECURITY.md](SECURITY.md). Do not file public GitHub issues for them.

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE). The Go module path is `github.com/lanternfold/prd-pr`.
