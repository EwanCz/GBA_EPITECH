package commands

import (
	"cartridge/internal/cli"
	"os/exec"
)

func emu(options []cli.Option, args []string) error {
	return exec.Command("make", "run").Run()
}

func MakeEmu() (cli.Command, error) {
	return cli.MakeCommand("emu", "start the emulator", nil, emu), nil
}
