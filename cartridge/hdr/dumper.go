package hdr

import (
	"cartridge/command"
	"cartridge/hdr/checksum"
	"cartridge/hdr/code"
	"cartridge/hdr/logo"
	"cartridge/hdr/rom"
	"errors"
	"fmt"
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

func validReserve(file []byte) bool {
	reserves := [][]byte{file[0xb5:][:7], file[0xbe:][:2]}

	for _, reserve := range reserves {
		for _, value := range reserve {
			if value != 0x00 {
				return false
			}
		}
	}
	return true

}

func dump(options []string, args []string) error {
	file, err := open_file(args)
	if err != nil {
		return err
	}
	header := Header{}
	header.rom_entrypoint = rom.MakeEntryPoint(file[0x00:][:4])
	header.nintendo_logo = logo.Make(file[0x04:][:156])
	header.game_title = string(file[0xa0:][:12])
	header.game_code = code.MakeGameCode(file[0xac:][:4])
	header.maker_code = code.MakeMakerCode(file[0xB0:][:2])
	header.fixed_value = file[0xb2] == 0x96
	header.unit_code = file[0xb3]
	header.device_type = file[0xb4]
	header.reserved = validReserve(file)
	header.software_version = file[0xbc]
	header.checksum = checksum.Make(file)

	fmt.Println(header.toString())
	return nil
}

func makeDump() command.Command {
	cmd := command.MakeCommand("dump", "dump / display cartridge header information", []command.Option{}, dump)

	return cmd

}
