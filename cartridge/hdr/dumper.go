package hdr

import (
	"cartridge/command"
	"encoding/binary"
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

func makeRomEtp(entry []byte) RomEntryPoint {
	rep := RomEntryPoint{opcode: "", valid: false}

	if entry[3] != 0xea {
		return rep
	}
	rep.raw = binary.LittleEndian.Uint32(entry)

	entry[3] = 0                                      // ignore the last to make entry the full offset
	offset := binary.LittleEndian.Uint32(entry)*4 + 8 // must 4-aligned so * 4, 8 is for the PC side effect

	if offset != HeaderSize {
		return rep
	}
	rep.opcode = fmt.Sprintf("b %#x", offset)
	rep.valid = true
	return rep
}

func makeNintentoLogo(logo []byte) NintendoLogo {
	nl := NintendoLogo{valid: false, debugging: false}

	for i := range LogoDebugByte {
		if logo[i] != nintendo_logo[i] {
			fmt.Println("fail", i)
			return nl
		}
	}
	nl.valid = true
	nl.debugging = logo[LogoDebugByte]&DebugBitsMask == DebugBitsMask
	return nl
}

func dump(options []string, args []string) error {
	file, err := open_file(args)
	if err != nil {
		return err
	}
	header := Header{}
	header.rom_entrypoint = makeRomEtp(file[0:][:4])
	header.nintendo_logo = makeNintentoLogo(file[4:][:156])
	for _, value := range file[150:][:20] {

		fmt.Printf("%#x\n", value)

	}
	header.game_title = string(file[160:][:12])

	fmt.Println(header.toString())
	return nil
}

func makeDump() command.Command {
	cmd := command.MakeCommand("dump", "dump / display cartridge header information", []command.Option{}, dump)

	return cmd

}
