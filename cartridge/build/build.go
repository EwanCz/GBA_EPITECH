package build

import (
	"cartridge/command"
	"os/exec"
)

func build(options []command.Option, args []string) error {
	return exec.Command("make", "build").Run()
}

func MakeBuild() (command.Command, error) {
	return command.MakeCommand("build", "build abstraction", nil, build), nil
}
