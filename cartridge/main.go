package main

import (
	"os"

	"cartridge/command"
	"cartridge/parser"
)

func CreateCartridge() command.Command {

	cmd := command.MakeCommand("cartridge", "Cartridge SDK CLI entry", []command.Option{}, nil)

	return cmd
}

func main() {
	args := os.Args[1:]
	params, err := parser.Parse(args)
	cmd := CreateCartridge()
	if err != nil {
		cmd.Help()
		return
	}
	cmd.Exec(params)
}
