package hdr

import (
	"cartridge/command"
	"errors"
)

func MakeHdr() (command.Command, error) {
	hdr := command.MakeCommand("hdr", "Header commands", []command.Option{}, nil)

	gen, err := makeGen()
	if err != nil {
		return hdr, errors.New(err.Error() + " in Hdr")
	}

	subs := []command.Command{
		makeDump(),
		gen,
	}

	for _, sub := range subs {
		if err := hdr.AddSub(sub); err != nil {
			return hdr, errors.New(err.Error() + " in Hdr")
		}
	}

	return hdr, nil

}
