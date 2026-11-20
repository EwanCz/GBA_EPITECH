package command

import (
	"cartridge/parser"
	"fmt"
	"slices"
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
	help := fmt.Sprintf("%s\n    %s\n\n", cmd.name, cmd.description)

	help += "Options:\n"
	for option := range slices.Values(cmd.options) {
		help += "\t" + option.Name + "  " + option.Description + "\n"
	}
	help += "\n"

	help += "Command:\n"
	for cmd := range cmd.subCommands.GetAll() {
		help += "\t" + cmd.name + "  " + cmd.description + "\n"
	}
	help += "\n"

	fmt.Println(help)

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
