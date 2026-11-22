package command

import (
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
			return errors.New("Command already exist: ( " + command.name + " )")
		}
	}
	registry.commands = append(registry.commands, command)
	return nil
}

func (registry *CommandRegistry) Execute(command string, parameter Params) error {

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
