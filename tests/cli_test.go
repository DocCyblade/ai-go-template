package tests

import (
	"os/exec"
	"testing"
)

func TestVersionFlag(t *testing.T) {
	cmd := exec.Command("go", "run", "./cmd/ai-go-template", "--version")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) == 0 {
		t.Fatalf("expected version output, got empty")
	}
}

func TestGreetDefault(t *testing.T) {
	cmd := exec.Command("go", "run", "./cmd/ai-go-template", "greet")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(out) != "👋 Hello, friend!\n" {
		t.Fatalf("unexpected output: %q", string(out))
	}
}

func TestGreetCustomName(t *testing.T) {
	cmd := exec.Command("go", "run", "./cmd/ai-go-template", "greet", "--name", "Ken")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(out) != "👋 Hello, Ken!\n" {
		t.Fatalf("unexpected output: %q", string(out))
	}
}
