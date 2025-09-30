# Release Readiness Checklist

Run through this before sharing binaries or open-sourcing.

## Product & UX
- [ ] `--help` output accurate and tested
- [ ] README includes installation & usage examples
- [ ] Configuration file/env var documentation clear

## Quality
- [ ] `go test ./...` passing with coverage targets
- [ ] Manual QA of critical flows complete
- [ ] Benchmarks/performance within acceptable bounds

## Compliance & Security
- [ ] Dependency licenses reviewed
- [ ] Secrets/config sanitized; no sensitive data in repo
- [ ] Security scanning (gosec/govulncheck) run and issues addressed

## Operations
- [ ] Logging/metrics implemented if required
- [ ] Graceful shutdown & error handling validated
- [ ] Rollback/disable plan documented

## Packaging & Distribution
- [ ] Version bumped and tagged
- [ ] Binaries built for target platforms (macOS/Linux/Windows)
- [ ] Checksums/signatures generated
- [ ] Release notes/changelog updated

## Follow-Up
- [ ] Session recap logged with open questions
- [ ] Next slice or maintenance tasks captured in backlog
