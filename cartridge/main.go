package main

import (
	"fmt"
	"os"

	"cartridge/internal/cli"
	"cartridge/internal/commands"
)

func CreateCartridge() (cli.Command, error) {

	cmd := cli.MakeCommand("cartridge", "Cartridge SDK CLI entry", []cli.Option{}, nil)

	factories := []cli.SubFactory{
		commands.MakeHdr,
		commands.MakeBuild,
		commands.MakeEmu,
		commands.MakeConv,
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
