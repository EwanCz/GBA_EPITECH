package hdr

import (
	"cartridge/command"
	"fmt"
)

func dump(options []string, args []string) {
	fmt.Printf("love it")
}

func makeDump() command.Command {
	cmd := command.MakeCommand("dump", "dump / display cartridge header information", []command.Option{}, dump)

	return cmd

}
