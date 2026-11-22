package command

import (
	"fmt"
	"slices"
)

type Executer func(options []Option, args []string) error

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

func (cmd *Command) Exec(args []string) error {
	params, err := Parse(args, cmd.options)

	if err != nil {
		cmd.Help()
		return err
	}

	// check if help is used (allways first because auto added)
	if slices.ContainsFunc(cmd.options, func(o Option) bool {
		return o.Used && slices.Contains(o.Names, "--help")

	}) {
		cmd.Help()
		return nil
	}
	if cmd.executor != nil {
		return cmd.executor(cmd.options, params)
	}
	if params[0] == "" {
		cmd.Help()
		return nil
	}
	return cmd.subCommands.Execute(params[0], params[1:])
}
