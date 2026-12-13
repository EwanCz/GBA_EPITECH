package gbaheader

import (
	"errors"
	"slices"
)

// Header
type Header struct {
	rom_entrypoint EntryPoint // 000h    4     ROM Entry Point
	nintendo_logo  Logo       // 004h    156   Nintendo Logo
	game_title     GameTitle  // 0A0h    12    Game Title
	game_code      GameCode   // 0ACh    4     Game Code
	maker_code     MakerCode  // 0B0h    2     Maker Code
	fixed_value    FixedValue // 0B2h    1     Fixed value
	unit_code      ByteValue  // 0B3h    1     Main unit code
	device_type    ByteValue  // 0B4h    1     Device type
	reserved       Reserved
	// 0B5h    7     Reserved Area (should be zero filled)
	software_version ByteValue // 0BCh    1     Software version
	checksum         CheckSum  // 0BDh    1     Complement check
	// 0BEh    2     Reserved Area (should be zero filled)
}

func (hd *Header) Make(bytes []byte) error {
	if len(bytes) < int(HeaderSize) {
		return errors.New("Header to small")
	}

	hd.rom_entrypoint = MakeEntryPoint(bytes[0x00:][:4])
	hd.nintendo_logo = MakeLogo(bytes[0x04:][:156])
	hd.game_title = MakeGameTitle(bytes[0xa0:][:TitleSize])
	hd.game_code = MakeGameCode(bytes[0xac:][:4])
	hd.maker_code = MakeMakerCode(bytes[0xB0:][:2])
	hd.fixed_value = MakeFixedValue(bytes[0xb2])
	hd.unit_code = MakeByteValue("unit_code", bytes[0xb3])
	hd.device_type = MakeByteValue("device_type", bytes[0xb4])
	hd.reserved = MakeReserved(bytes)
	hd.software_version = MakeByteValue("software_version", bytes[0xbc])
	hd.checksum = MakeCheckSum(bytes)

	return nil
}

func (hd *Header) SetName(name string) {
	hd.game_title = GameTitle{Value: name}
}

func (hd *Header) SetGameCode(gc GameCode) {
	hd.game_code = gc
}

func (hd *Header) SetMakerCode(mc MakerCode) {
	hd.maker_code = mc
}

func (hd *Header) ToBytes() []byte {
	bytes := []byte{}

	bytes = append(bytes, MakeEntryPointBytes()...)
	bytes = append(bytes, MakeLogoBytes()...)
	bytes = append(bytes, hd.game_title.Gen()...)
	bytes = append(bytes, hd.game_code.ToBytes()...)
	bytes = append(bytes, hd.maker_code.ToBytes()...)
	bytes = append(bytes, MakeFixedByte())
	bytes = append(bytes, 0x00)                              // Main unit code
	bytes = append(bytes, 0x00)                              // Device type
	bytes = append(bytes, slices.Repeat([]byte{0x00}, 7)...) // Reserved
	bytes = append(bytes, 0x00)                              // software_version
	bytes = append(bytes, MakeCheckSumByte(bytes))           // checksum
	bytes = append(bytes, slices.Repeat([]byte{0x00}, 2)...) // Reserved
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
