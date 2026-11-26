package emu

import (
	"cartridge/command"
	"os/exec"
)

func emu(options []command.Option, args []string) error {
	return exec.Command("make", "run").Run()
}

func MakeEmu() (command.Command, error) {
	return command.MakeCommand("emu", "start the emulator", nil, emu), nil
}
