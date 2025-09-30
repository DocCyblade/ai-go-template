# Project TODO

## Immediate Setup
- [ ] Initialize git repo (`git init`, add remote).
- [ ] Set module path in `go.mod` (e.g., `module github.com/ken/awesome-cli`).
- [ ] Install tooling (`brew install go just golangci-lint`, optional `pipx install pre-commit`).
- [ ] Run `just deps` to install Go tools and sync modules.
- [ ] Install pre-commit hooks (`pre-commit install`).

## Project Personalization
- [ ] Rename packages/namespaces from `ai-go-template` to project name.
- [ ] Update metadata in `README.md`, `internal/app/version.go`, and `cmd/`.
- [ ] Configure `.env` from `.env.example` if using environment variables.
- [ ] Adjust `config/settings.yaml` to reflect real defaults.

## Validation
- [ ] Run `just lint` (golangci-lint) and fix findings.
- [ ] Run `just test` to ensure Go tests pass.
- [ ] Run `just run -- --name Friend` to confirm CLI works.
- [ ] Run `just build` to produce binaries for macOS/Linux.
- [ ] Execute CI workflow locally (`act`) or via GitHub.

## Documentation & Workflow
- [ ] Complete `templates/project-kickoff-checklist.md`.
- [ ] Draft first thin slice with `templates/thin-slice-plan-template.md`.
- [ ] Use `docs/prompts/ai-prompt-go.txt` for initial AI session.
- [ ] Append session recap to `docs/ai-sessions.md` each time.
- [ ] Align tasks with `docs/workflows/go-cli.md` stage guidance.

## Optional Enhancements
- [ ] Add metrics (Prometheus), logging (zap/zerolog), or tracing.
- [ ] Set up cross-compilation matrix in CI (Windows, ARM).
- [ ] Package releases via `goreleaser` or `nfpm`.
- [ ] Provide Homebrew tap or `go install` instructions.
