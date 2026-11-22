package command

import (
	"bytes"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

func captureStdout(t *testing.T, f func()) string {
	t.Helper()

	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create pipe: %v", err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()

	f()

	if err := w.Close(); err != nil {
		t.Fatalf("failed to close pipe: %v", err)
	}
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatalf("failed to read pipe: %v", err)
	}
	return buf.String()
}

func TestMakeCommand_AppendsHelpOption(t *testing.T) {
	cmd := MakeCommand("root", "root desc", []Option{{Names: []string{"-v"}, Description: "verbose"}}, nil)

	if len(cmd.options) != 2 {
		t.Fatalf("expected 2 options (original + help), got %d", len(cmd.options))
	}
	last := cmd.options[len(cmd.options)-1]
	if last.Names[0] != "--help" {
		t.Fatalf("expected last option to be --help, got %v", last.Names)
	}
}

func TestCommand_Exec_HelpOptionSkipsExecutor(t *testing.T) {
	called := false
	cmd := MakeCommand("root", "root desc", nil, func(options []Option, args []string) error {
		called = true
		return nil
	})

	out := captureStdout(t, func() {
		err := cmd.Exec([]string{"--help"})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	if called {
		t.Fatal("executor should not run when --help is passed")
	}
	if !strings.Contains(out, "root") || !strings.Contains(out, "root desc") {
		t.Fatalf("expected help output to mention name and description, got %q", out)
	}
}

func TestCommand_Exec_CallsExecutorWithArgs(t *testing.T) {
	var gotOptions []Option
	var gotArgs []string
	cmd := MakeCommand("root", "root desc", nil, func(options []Option, args []string) error {
		gotOptions = options
		gotArgs = args
		return nil
	})

	// Leading tokens that don't start with "-" are never parsed as options,
	// so they all flow through to args as-is.
	err := cmd.Exec([]string{"a", "b"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(gotArgs) != 2 || gotArgs[0] != "a" || gotArgs[1] != "b" {
		t.Fatalf("executor got unexpected args: %v", gotArgs)
	}
	if len(gotOptions) != 1 || gotOptions[0].Names[0] != "--help" || gotOptions[0].Used {
		t.Fatalf("expected only the unused auto-added --help option, got %v", gotOptions)
	}
}

func TestCommand_Exec_OptionConsumesTrailingTokensAsGiven(t *testing.T) {
	var gotOptions []Option
	var gotArgs []string
	verbose := Option{Names: []string{"--verbose"}, Description: "verbose"}
	cmd := MakeCommand("root", "root desc", []Option{verbose}, func(options []Option, args []string) error {
		gotOptions = options
		gotArgs = args
		return nil
	})

	// Once an option token is seen, every following non-option token is
	// consumed as that option's Given values rather than left as args.
	err := cmd.Exec([]string{"--verbose", "x", "y"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(gotArgs) != 0 {
		t.Fatalf("expected no positional args, got %v", gotArgs)
	}

	i := slices.IndexFunc(gotOptions, func(o Option) bool { return slices.Contains(o.Names, "--verbose") })
	if i == -1 {
		t.Fatal("expected --verbose option to be present")
	}
	if !gotOptions[i].Used {
		t.Fatal("expected --verbose to be marked Used")
	}
	if len(gotOptions[i].Given) != 2 || gotOptions[i].Given[0] != "x" || gotOptions[i].Given[1] != "y" {
		t.Fatalf("expected Given [x y], got %v", gotOptions[i].Given)
	}
}

func TestCommand_Exec_UnknownOptionReturnsErrorAndPrintsHelp(t *testing.T) {
	cmd := MakeCommand("root", "root desc", nil, func(options []Option, args []string) error {
		return nil
	})

	var err error
	out := captureStdout(t, func() {
		err = cmd.Exec([]string{"--bogus"})
	})

	if err == nil {
		t.Fatal("expected error for unknown option")
	}
	if !strings.Contains(out, "root desc") {
		t.Fatalf("expected help output on parse error, got %q", out)
	}
}

func TestCommand_Exec_PropagatesExecutorError(t *testing.T) {
	wantErr := errors.New("boom")
	cmd := MakeCommand("root", "root desc", nil, func(options []Option, args []string) error {
		return wantErr
	})

	err := cmd.Exec([]string{"x"})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected %v, got %v", wantErr, err)
	}
}

func TestCommand_Exec_DispatchesToSubcommand(t *testing.T) {
	var gotArgs []string
	sub := MakeCommand("sub", "sub desc", nil, func(options []Option, args []string) error {
		gotArgs = args
		return nil
	})

	root := MakeCommand("root", "root desc", nil, nil)
	if err := root.AddSub(sub); err != nil {
		t.Fatalf("unexpected error adding sub: %v", err)
	}

	err := root.Exec([]string{"sub", "extra"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(gotArgs) != 1 || gotArgs[0] != "extra" {
		t.Fatalf("expected sub executor to receive [extra], got %v", gotArgs)
	}
}

func TestCommand_Exec_UnknownSubcommandReturnsNil(t *testing.T) {
	root := MakeCommand("root", "root desc", nil, nil)

	err := root.Exec([]string{"missing"})
	if err != nil {
		t.Fatalf("expected nil error for unknown subcommand (current registry behavior), got %v", err)
	}
}

func TestCommand_Exec_NoExecutorEmptyArgPrintsHelp(t *testing.T) {
	root := MakeCommand("root", "root desc", nil, nil)

	out := captureStdout(t, func() {
		err := root.Exec([]string{""})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	if !strings.Contains(out, "root desc") {
		t.Fatalf("expected help output, got %q", out)
	}
}

// Exec indexes the parsed args slice at [0] without checking its length
// first. Parse returns an empty (zero-length) slice when no args at all are
// given, so this path panics for exactly the input it seems meant to handle:
// running the CLI with zero arguments.
func TestCommand_Exec_EmptyArgsPanicsOnMissingBoundsCheck(t *testing.T) {
	root := MakeCommand("root", "root desc", nil, nil)

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic: Exec indexes parsed args[0] without checking length")
		}
	}()

	_ = root.Exec([]string{})
}

func TestCommand_AddSub_DuplicateNameReturnsError(t *testing.T) {
	root := MakeCommand("root", "root desc", nil, nil)
	sub1 := MakeCommand("sub", "first", nil, nil)
	sub2 := MakeCommand("sub", "second", nil, nil)

	if err := root.AddSub(sub1); err != nil {
		t.Fatalf("unexpected error adding first sub: %v", err)
	}
	if err := root.AddSub(sub2); err == nil {
		t.Fatal("expected error when adding a duplicate sub command name")
	}
}

func TestCommand_AddSubsFromFactory_Success(t *testing.T) {
	root := MakeCommand("root", "root desc", nil, nil)
	factories := []SubFactory{
		func() (Command, error) { return MakeCommand("a", "a desc", nil, nil), nil },
		func() (Command, error) { return MakeCommand("b", "b desc", nil, nil), nil },
	}

	if err := root.AddSubsFromFactory(factories); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(root.subCommands.commands) != 2 {
		t.Fatalf("expected 2 sub commands registered, got %d", len(root.subCommands.commands))
	}
}

func TestCommand_AddSubsFromFactory_FactoryErrorPropagates(t *testing.T) {
	root := MakeCommand("root", "root desc", nil, nil)
	wantErr := errors.New("factory failed")
	factories := []SubFactory{
		func() (Command, error) { return Command{}, wantErr },
	}

	err := root.AddSubsFromFactory(factories)
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected %v, got %v", wantErr, err)
	}
}

func TestCommand_AddSubsFromFactory_DuplicateErrorPropagates(t *testing.T) {
	root := MakeCommand("root", "root desc", nil, nil)
	factories := []SubFactory{
		func() (Command, error) { return MakeCommand("dup", "first", nil, nil), nil },
		func() (Command, error) { return MakeCommand("dup", "second", nil, nil), nil },
	}

	if err := root.AddSubsFromFactory(factories); err == nil {
		t.Fatal("expected error from duplicate sub command name")
	}
}

func TestCommand_Help_ListsOptionsAndSubcommands(t *testing.T) {
	root := MakeCommand("root", "root desc", []Option{{Names: []string{"-v"}, Description: "verbose"}}, nil)
	if err := root.AddSub(MakeCommand("sub", "sub desc", nil, nil)); err != nil {
		t.Fatalf("unexpected error adding sub: %v", err)
	}

	out := captureStdout(t, func() { root.Help() })

	for _, want := range []string{"root", "root desc", "-v", "verbose", "--help", "sub", "sub desc"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected help output to contain %q, got %q", want, out)
		}
	}
}

func TestCommand_Help_NoSubcommandsOmitsCommandSection(t *testing.T) {
	root := MakeCommand("root", "root desc", nil, nil)

	out := captureStdout(t, func() { root.Help() })

	if strings.Contains(out, "Command:") {
		t.Fatalf("expected no Command: section without sub commands, got %q", out)
	}
}
