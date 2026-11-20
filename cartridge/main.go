package main

import (
	"fmt"
	"os"

	"cartridge/command"
	"cartridge/hdr"
	"cartridge/parser"
)

func CreateCartridge() (command.Command, error) {

	cmd := command.MakeCommand("cartridge", "Cartridge SDK CLI entry", []command.Option{}, nil)

	factories := []command.SubFactory{
		hdr.MakeHdr,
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
	params := parser.Parse(args)
	err = cmd.Exec(params)
	if err != nil {
		fmt.Println(err)
		return
	}
}
