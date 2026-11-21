package hdr

import (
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
	// marker_code    string // 0B0h    2     Maker Code
	// fixed_value    string // 0B2h    1     Fixed value
	// unit_code      string // 0B3h    1     Main unit code
	// device_type    string // 0B4h    1     Device type
	// 0B5h    7     Reserved Area (should be zero filled)
	// software_version string // 0BCh    1     Software version
	// checksum         string // 0BDh    1     Complement check
	// 0BEh    2     Reserved Area (should be zero filled)
}

func (hd *Header) toString() string {
	var sb strings.Builder

	fmt.Fprintf(&sb, "entry:\n -> valid: %t\n -> raw: %#x\n -> opcode: %s\n", hd.rom_entrypoint.Valid, hd.rom_entrypoint.Raw, hd.rom_entrypoint.Opcode)
	fmt.Fprintf(&sb, "nintendo_logo:\n -> valid: %t\n -> debugging: %t\n", hd.nintendo_logo.Valid, hd.nintendo_logo.Debugging)
	fmt.Fprintf(&sb, "game_title: %s\n", hd.game_title)
	fmt.Fprintf(&sb, "game_code:\n --> code: %s\n --> date: %s\n --> language: %s\n ", hd.game_code.Code, hd.game_code.Date, hd.game_code.Language)

	return sb.String()

}
