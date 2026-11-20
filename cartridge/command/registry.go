package command

import (
	"cartridge/parser"
	"errors"
	"iter"
	"slices"
)

type CommandRegistry struct {
	commands []Command
}

func (registry *CommandRegistry) Register(command Command) error {
	for i := range registry.commands {
		if registry.commands[i].name == command.name {
			return errors.New("Command already exist")
		}
	}
	registry.commands = append(registry.commands, command)
	return nil
}

func (registry *CommandRegistry) Execute(command string, parameter parser.Params) error {

	for i := range registry.commands {
		if registry.commands[i].name == command {
			return registry.commands[i].Exec(parameter)
		}
	}
	return nil
}

func (registry *CommandRegistry) GetAll() iter.Seq[Command] {
	return slices.Values(registry.commands)
}
