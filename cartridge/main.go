package main

import (
	"fmt"
	"os"

	"cartridge/build"
	"cartridge/command"
	"cartridge/emu"
	"cartridge/hdr"
)

func CreateCartridge() (command.Command, error) {

	cmd := command.MakeCommand("cartridge", "Cartridge SDK CLI entry", []command.Option{}, nil)

	factories := []command.SubFactory{
		hdr.MakeHdr,
		build.MakeBuild,
		emu.MakeEmu,
	}
	if err := cmd.AddSubsFromFactory(factories); err != nil {
		return cmd, err
	}

	return cmd, nil
}

func main() {
	args := os.Args[1:]
	cmd, err := CreateCartridge()
	if err != nil {
		fmt.Println(err)
		return
	}
	err = cmd.Exec(args)
	if err != nil {
		fmt.Println(err)
		return
	}
}
