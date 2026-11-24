package hdr

import (
	"cartridge/hdr/checksum"
	"cartridge/hdr/code"
	"cartridge/hdr/fixed"
	"cartridge/hdr/logo"
	"cartridge/hdr/rawbyte"
	"cartridge/hdr/reserved"
	"cartridge/hdr/rom"
	"cartridge/hdr/title"
	"errors"
	"slices"
)

// Header
type Header struct {
	rom_entrypoint rom.EntryPoint    // 000h    4     ROM Entry Point
	nintendo_logo  logo.Logo         // 004h    156   Nintendo Logo
	game_title     title.GameTitle   // 0A0h    12    Game Title
	game_code      code.GameCode     // 0ACh    4     Game Code
	maker_code     code.MakerCode    // 0B0h    2     Maker Code
	fixed_value    fixed.FixedValue  // 0B2h    1     Fixed value
	unit_code      rawbyte.ByteValue // 0B3h    1     Main unit code
	device_type    rawbyte.ByteValue // 0B4h    1     Device type
	reserved       reserved.Reserved
	// 0B5h    7     Reserved Area (should be zero filled)
	software_version rawbyte.ByteValue // 0BCh    1     Software version
	checksum         checksum.CheckSum // 0BDh    1     Complement check
	// 0BEh    2     Reserved Area (should be zero filled)
	// 0C0h    36    Multiboot Header Entries
}

func (hd *Header) Make(bytes []byte) error {
	if len(bytes) < int(rom.HeaderSize) {
		return errors.New("Header to small")
	}

	hd.rom_entrypoint = rom.MakeEntryPoint(bytes[0x00:][:4])
	hd.nintendo_logo = logo.Make(bytes[0x04:][:156])
	hd.game_title = title.Make(bytes[0xa0:][:title.Size])
	hd.game_code = code.Make(bytes[0xac:][:4])
	hd.maker_code = code.MakeMakerCode(bytes[0xB0:][:2])
	hd.fixed_value = fixed.Make(bytes[0xb2])
	hd.unit_code = rawbyte.Make("unit_code", bytes[0xb3])
	hd.device_type = rawbyte.Make("device_type", bytes[0xb4])
	hd.reserved = reserved.Make(bytes)
	hd.software_version = rawbyte.Make("software_version", bytes[0xbc])
	hd.checksum = checksum.Make(bytes)

	return nil
}

func (hd *Header) setName(name string) {
	hd.game_title = title.GameTitle{Value: name}
}

func (hd *Header) ToBytes() []byte {
	bytes := []byte{}

	bytes = append(bytes, rom.MakeBytes()...)
	bytes = append(bytes, logo.MakeBytes()...)
	bytes = append(bytes, hd.game_title.Gen()...)
	bytes = append(bytes, hd.game_code.ToBytes()...)
	bytes = append(bytes, hd.maker_code.ToBytes()...)
	bytes = append(bytes, fixed.MakeByte())
	bytes = append(bytes, 0x00)                                      // Main unit code
	bytes = append(bytes, 0x00)                                      // Device type
	bytes = append(bytes, slices.Repeat([]byte{0x00}, 7)...)         // Reserved
	bytes = append(bytes, 0x00)                                      // software_version
	bytes = append(bytes, checksum.MakeByte(bytes))                  // checksum
	bytes = append(bytes, slices.Repeat([]byte{0x00}, 2)...)         // Reserved
	bytes = append(bytes, slices.Repeat([]byte{0x00}, 0xe0-0xc0)...) //  Multiboot Header Entries space

	return bytes
}

func (hd *Header) Print(depth int) {
	hd.rom_entrypoint.Print(depth)
	hd.nintendo_logo.Print(depth)
	hd.game_title.Print(depth)
	hd.game_code.Print(depth)
	hd.maker_code.Print(depth)
	hd.fixed_value.Print(depth)
	hd.unit_code.Print(depth)
	hd.device_type.Print(depth)
	hd.reserved.Print(depth)
	hd.software_version.Print(depth)
	hd.checksum.Print(depth)
}
