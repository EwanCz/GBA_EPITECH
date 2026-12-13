package commands

import (
	"cartridge/internal/cli"
	"os/exec"
)

func build(options []cli.Option, args []string) error {
	return exec.Command("make", "build").Run()
}

func MakeBuild() (cli.Command, error) {
	return cli.MakeCommand("build", "build abstraction", nil, build), nil
}
