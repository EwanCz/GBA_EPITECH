package command

import (
	"errors"
	"testing"
)

func TestCommandRegistry_RegisterAndExecute(t *testing.T) {
	var called bool
	registry := CommandRegistry{}
	cmd := MakeCommand("greet", "greet desc", nil, func(options []Option, args []string) error {
		called = true
		return nil
	})

	if err := registry.Register(cmd); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err := registry.Execute("greet", []string{})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !called {
		t.Fatal("expected the registered command's executor to run")
	}
}

func TestCommandRegistry_Register_DuplicateNameReturnsError(t *testing.T) {
	registry := CommandRegistry{}
	first := MakeCommand("greet", "first", nil, nil)
	second := MakeCommand("greet", "second", nil, nil)

	if err := registry.Register(first); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := registry.Register(second); err == nil {
		t.Fatal("expected error when registering a duplicate command name")
	}
}

func TestCommandRegistry_Execute_OnlyMatchingCommandRuns(t *testing.T) {
	var ranA, ranB bool
	registry := CommandRegistry{}
	_ = registry.Register(MakeCommand("a", "a desc", nil, func(options []Option, args []string) error {
		ranA = true
		return nil
	}))
	_ = registry.Register(MakeCommand("b", "b desc", nil, func(options []Option, args []string) error {
		ranB = true
		return nil
	}))

	if err := registry.Execute("b", []string{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ranA {
		t.Fatal("command a should not have run")
	}
	if !ranB {
		t.Fatal("command b should have run")
	}
}

func TestCommandRegistry_Execute_PropagatesCommandError(t *testing.T) {
	wantErr := errors.New("boom")
	registry := CommandRegistry{}
	_ = registry.Register(MakeCommand("fail", "fail desc", nil, func(options []Option, args []string) error {
		return wantErr
	}))

	err := registry.Execute("fail", []string{})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected %v, got %v", wantErr, err)
	}
}

// Execute returns nil, not an error, when no command matches the given
// name. This documents the current (arguably surprising) behavior rather
// than asserting it is correct.
func TestCommandRegistry_Execute_UnknownCommandReturnsNil(t *testing.T) {
	registry := CommandRegistry{}

	err := registry.Execute("missing", []string{})
	if err != nil {
		t.Fatalf("expected nil for an unknown command, got %v", err)
	}
}

func TestCommandRegistry_GetAll_ReturnsAllRegisteredCommands(t *testing.T) {
	registry := CommandRegistry{}
	_ = registry.Register(MakeCommand("a", "a desc", nil, nil))
	_ = registry.Register(MakeCommand("b", "b desc", nil, nil))

	seen := map[string]bool{}
	for cmd := range registry.GetAll() {
		seen[cmd.name] = true
	}

	if len(seen) != 2 || !seen["a"] || !seen["b"] {
		t.Fatalf("expected GetAll to yield both commands, got %v", seen)
	}
}

func TestCommandRegistry_GetAll_EmptyRegistry(t *testing.T) {
	registry := CommandRegistry{}

	count := 0
	for range registry.GetAll() {
		count++
	}
	if count != 0 {
		t.Fatalf("expected no commands, got %d", count)
	}
}
