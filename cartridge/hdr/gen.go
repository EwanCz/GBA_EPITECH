package hdr

import (
	"cartridge/command"
	"fmt"
)

func gen(options []command.Option, args []string) error {

	for _, value := range options {
		fmt.Println(value)
	}
	return nil
}

func makeGen() command.Command {
	options := []command.Option{
		{
			Names: []string{"-b", "--binary"},
			Params: []command.OptionParam{
				command.MakeOptionParam(true, "FILE"),
			},
			Description: "input binary file [required]",
		},
		{
			Names: []string{"-o", "--output"},
			Params: []command.OptionParam{
				command.MakeOptionParam(true, "FILE"),
			},
			Description: "ouput filename [required]",
		},
		{
			Names: []string{"-n", "--name"},
			Params: []command.OptionParam{
				command.MakeOptionParam(true, "TEXT"),
			},
			Description: "internal cartridge name (default: filename)",
		},
	}

	cmd := command.MakeCommand("gen", "header generation", options, gen)

	return cmd
}
