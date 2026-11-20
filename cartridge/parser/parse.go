package parser

import (
	"errors"
	"strings"
)

type Params struct {
	Options []string
	Command string
	Args    []string
}

func Parse(args []string) (input Params, err error) {
	args_len := len(args)
	ui := Params{}
	i := 0

	for ; i < args_len && strings.HasPrefix(args[i], "--"); i++ {
		ui.Options = append(ui.Options, args[i])
	}

	if i == args_len {
		return input, errors.New("missing parameters")
	}
	ui.Command = args[i]
	for ; i < args_len; i++ {
		ui.Args = append(ui.Args, args[i])
	}
	return ui, nil

}
