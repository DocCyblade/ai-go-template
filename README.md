# AI Go CLI Template

Starter repo for Go-based CLIs built with the AI workflow playbook. Includes Typer-like ergonomics via Cobra/Urfave (swap as needed), automation, tests, and docs tuned for solo builders.

## Quick Start
1. `git init` (or clone) and set the module path in `go.mod`.
2. Ensure Go ≥ 1.22 is installed (`asdf`, `gvm`, or official installer).
3. Install tooling: `brew install just golangci-lint` (optional: `pipx install pre-commit`).
4. Run `just deps` to install Go tools and sync modules.
5. Execute `just build`, `just lint`, `just test`, and `just run -- --help` to validate the template.

## Project Layout
- `cmd/ai-go-template/main.go` – CLI entrypoint.
- `internal/app/cli.go` – Cobra command definitions.
- `internal/app/version.go` – version metadata.
- `tests/cli_test.go` – smoke tests using `testing` + `exec.Command`.
- `config/settings.yaml` – sample config file.
- `docs/` – workflow guide, prompts, session log, template index.
- `templates/` – kickoff, thin-slice, release checklists.
- `justfile` – automation tasks for deps/lint/test/build/run/ci.

## Workflow References
- Go workflow guide: [`docs/workflows/go-cli.md`](docs/workflows/go-cli.md)
- Kickoff prompt: [`docs/prompts/ai-prompt-go.txt`](docs/prompts/ai-prompt-go.txt)
- Session recap: [`docs/prompts/ai-prompt-session-recap.txt`](docs/prompts/ai-prompt-session-recap.txt)
- Checklist index: [`docs/templates.md`](docs/templates.md)

## Next Steps
- Update module names (`github.com/yourname/yourapp`) and package paths.
- Customize CLI commands and tests per your use case.
- Fill out kickoff and thin-slice templates before first AI session.
- Log AI session recaps in `docs/ai-sessions.md` using the prompt template.
- Wire up GitHub Actions/CI for your preferred deployment targets.
