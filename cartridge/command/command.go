package command

import (
	"fmt"
)

type Executer func(options []string, args []string) error

type SubFactory func() (Command, error)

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

	help := Option{Names: []string{"--help"}, Params: nil, Description: "Show this message and exit."}

	return Command{name, description, append(options, help), CommandRegistry{}, exec}
}

func (cmd *Command) Help() {

	fmt.Printf("%s\n    %s\n\n", cmd.name, cmd.description)

	fmt.Print("Options:\n")
	for _, option := range cmd.options {
		option.Print()
	}

	if len(cmd.subCommands.commands) != 0 {
		fmt.Print("\nCommand:\n")
		for sub := range cmd.subCommands.GetAll() {
			fmt.Printf("\t%s:  %s\n", sub.name, sub.description)
		}
	}
	fmt.Println()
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

func (cmd *Command) Exec(params Params) error {
	for i := 0; i < len(params.Options); i++ {
		if params.Options[i] == "--help" {
			cmd.Help()
			return nil
		}
	}
	// Try Exec Current
	if cmd.executor != nil {
		return cmd.executor(params.Options, params.Args)
	}
	if params.Args[0] == "" {
		cmd.Help()
		return nil
	}
	return cmd.subCommands.Execute(params.Args[0], Parse(params.Args[1:]))
}
