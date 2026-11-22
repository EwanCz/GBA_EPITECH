package hdr

import (
	"cartridge/command"
	"cartridge/hdr/rom"
	"errors"
	"os"
)

func open_file(args []string) ([]byte, error) {
	if len(args) != 1 {
		return []byte{}, errors.New("dump take only one GBA_FILES as arguments")
	}
	file, err := os.ReadFile(args[0])

	if err != nil {
		return []byte{}, errors.New("failed to open: " + args[0])
	}
	return file, nil
}

func dump(options []command.Option, args []string) error {
	file, err := open_file(args)
	if err != nil {
		return err
	}
	header := Header{}

	err = header.Make(file[:rom.HeaderSize])
	if err != nil {
		return err
	}

	header.Print(0)
	return nil
}

func makeDump() command.Command {
	cmd := command.MakeCommand("dump", "dump / display cartridge header information", []command.Option{}, dump)

	return cmd
}
