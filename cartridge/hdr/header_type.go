package hdr

import (
	"cartridge/hdr/checksum"
	"cartridge/hdr/code"
	"cartridge/hdr/logo"
	"cartridge/hdr/rom"
	"fmt"
	"strings"
)

// Header
type Header struct {
	rom_entrypoint rom.EntryPoint // 000h    4     ROM Entry Point
	nintendo_logo  logo.Logo      // 004h    156   Nintendo Logo
	game_title     string         // 0A0h    12    Game Title
	game_code      code.GameCode  // 0ACh    4     Game Code
	maker_code     code.MakerCode // 0B0h    2     Maker Code
	fixed_value    bool           // 0B2h    1     Fixed value
	unit_code      byte           // 0B3h    1     Main unit code
	device_type    byte           // 0B4h    1     Device type
	reserved       bool
	// 0B5h    7     Reserved Area (should be zero filled)
	software_version byte              // 0BCh    1     Software version
	checksum         checksum.CheckSum // 0BDh    1     Complement check
	// 0BEh    2     Reserved Area (should be zero filled)
}

func (hd *Header) toString() string {
	var sb strings.Builder

	fmt.Fprintf(&sb, "entry:\n -> valid: %t\n -> raw: %#x\n -> opcode: %s\n", hd.rom_entrypoint.Valid, hd.rom_entrypoint.Raw, hd.rom_entrypoint.Opcode)
	fmt.Fprintf(&sb, "nintendo_logo:\n -> valid: %t\n -> debugging: %t\n", hd.nintendo_logo.Valid, hd.nintendo_logo.Debugging)
	fmt.Fprintf(&sb, "game_title: %s\n", hd.game_title)
	fmt.Fprintf(&sb, "game_code:\n --> code: %s\n --> date: %s\n --> language: %s\n", hd.game_code.Code, hd.game_code.Date, hd.game_code.Language)
	fmt.Fprintf(&sb, "maker_code:\n --> code: %s\n --> maker: %s\n", hd.maker_code.Code, hd.maker_code.Maker)
	fmt.Fprintf(&sb, "fixed_value: -->  valid: %t\n", hd.fixed_value)
	fmt.Fprintf(&sb, "unit_code: %#.2x\n", hd.unit_code)
	fmt.Fprintf(&sb, "device_type: %#.2x\n", hd.device_type)
	fmt.Fprintf(&sb, "reserved: %t\n", hd.reserved)
	fmt.Fprintf(&sb, "software_version: %#.2x\n", hd.software_version)
	fmt.Fprintf(&sb, "checksum:\n -->  valid: %t\n -->  rom: %#.2x\n -->  out: %#.2x\n", hd.checksum.Valid, hd.checksum.Rom, hd.checksum.Out)

	return sb.String()

}
