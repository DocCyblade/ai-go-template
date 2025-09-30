set shell := ["/bin/zsh", "-c"]

MODULE := "github.com/example/ai-go-template"

alias bootstrap := deps

default:
	@just --list

recipe deps:
	command -v go >/dev/null || echo "⚠️  Install Go (brew install go)"
	command -v golangci-lint >/dev/null || echo "⚠️  Install golangci-lint (brew install golangci-lint)"
	command -v pre-commit >/dev/null || echo "⚠️  Install pre-commit (pipx install pre-commit)"
	go mod tidy

recipe build:
	go build ./cmd/ai-go-template

recipe run *args:
	go run ./cmd/ai-go-template -- {{args}}

recipe fmt:
	gofmt -w cmd internal tests

recipe lint:
	golangci-lint run ./...

recipe test:
	go test ./...

recipe ci:
	just fmt
	just lint
	just test
