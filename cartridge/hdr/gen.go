package hdr

import (
	"cartridge/command"
	"cartridge/hdr/code"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
)

func getOutFile(options []command.Option) (string, error) {
	out, err := command.FindOption("-o", options)
	if err != nil {
		return "", err
	}
	if len(out.Given) != 1 {
		return "", errors.New("output need one file")
	}
	return out.Given[0], nil

}

func setName(hd *Header, options []command.Option, out string) error {
	op, err := command.FindOption("-n", options)
	name := out
	if err == nil && op.Used {
		nb := len(op.Given)
		if nb != 1 {
			return errors.New("need 1 option but found " + strconv.Itoa(nb))
		}
		name = op.Given[0]
	}
	hd.setName(name)
	return nil
}

func setGameCode(hd *Header, options []command.Option, out string) {
	hd.game_code = code.New()

	copy(hd.game_code.Abbrevation[:], out)

	op, err := command.FindOption("-l", options)
	if err != nil {
		return
	}
	if len(op.Given) != 1 {
		return
	}
	hd.game_code.SetLang(op.Given[0])

}

func gen(options []command.Option, args []string) error {
	hd := Header{}

	out, err := getOutFile(options)
	if err != nil {
		return nil
	}

	if err := setName(&hd, options, out); err != nil {
		return err
	}
	setGameCode(&hd, options, out)

	err = os.WriteFile(out, hd.ToBytes(), 0640)
	if err == nil {
		fmt.Print("Header Generated in " + out)
	}

	return err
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
		{
			Names: []string{"-l", "--language"},
			Params: []command.OptionParam{
				command.MakeOptionParam(true, slices.Collect(maps.Values(code.Languages))...),
			},
			Description: "Game Language (default: Japan)",
		},
	}

	cmd := command.MakeCommand("gen", "header generation", options, gen)

	return cmd
}
