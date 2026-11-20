package command

import (
	"cartridge/parser"
	"fmt"
	"strings"
)

type Executer func(options []string, args []string)

type SubFactory func() (Command, error)

type Option struct {
	Name        string
	Description string
}

type Command struct {
	name        string
	description string
	options     []Option
	subCommands CommandRegistry
	executor    Executer
}

func MakeCommand(name string,
	description string,
	options []Option,
	exec Executer) Command {

	help := Option{Name: "--help", Description: "Show this message and exit."}

	return Command{name, description, append(options, help), CommandRegistry{}, exec}
}

func (cmd *Command) Help() {
	var sb strings.Builder

	fmt.Fprintf(&sb, "%s\n    %s\n\n", cmd.name, cmd.description)

	sb.WriteString("Options:\n")
	for _, option := range cmd.options {
		fmt.Fprintf(&sb, "\t%s:  %s\n", option.Name, option.Description)
	}
	sb.WriteString("\n")

	sb.WriteString("Command:\n")
	for sub := range cmd.subCommands.GetAll() {
		fmt.Fprintf(&sb, "\t%s:  %s\n", sub.name, sub.description)
	}
	sb.WriteString("\n")

	fmt.Println(sb.String())
}

func (cmd *Command) AddSub(command Command) error {
	return cmd.subCommands.Register(command)
}

func (cmd *Command) AddSubsFromFactory(subs []SubFactory) error {
	for _, make := range subs {
		sub, err := make()
		if err != nil {
			return err
		}

		if err := cmd.AddSub(sub); err != nil {
			return err
		}
	}

	return nil
}

func (cmd *Command) Exec(params parser.Params) {
	for i := 0; i < len(params.Options); i++ {
		if params.Options[i] == "--help" {
			cmd.Help()
			return
		}
	}
	// Try Exec Current
	if params.Command == "" {
		if len(cmd.subCommands.commands) == 0 && cmd.executor != nil {
			cmd.executor(params.Options, params.Args)
		} else {
			cmd.Help()
		}
		return
	}
	// launch subCommand
	cmd.subCommands.Execute(params.Command, parser.Parse(params.Args))
}
