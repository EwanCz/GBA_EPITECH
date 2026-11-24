package rom

import (
	"cartridge/hdr/printer"
	"encoding/binary"
	"fmt"
)

const HeaderSize uint32 = 192
const Start uint32 = 0x08000000

const CommonRomEntry uint32 = 0xea00002e

type EntryPoint struct {
	Valid  bool
	Raw    uint32
	Opcode string
}

func MakeEntryPoint(entry []byte) EntryPoint {
	rep := EntryPoint{Opcode: "", Valid: false}

	if entry[3] != 0xea {
		return rep
	}
	rep.Raw = binary.LittleEndian.Uint32(entry)

	entry[3] = 0                                      // ignore the last to make entry the full offset
	offset := binary.LittleEndian.Uint32(entry)*4 + 8 // must 4-aligned so * 4, 8 is for the PC side effect

	if offset != HeaderSize {
		return rep
	}
	rep.Opcode = fmt.Sprintf("b %#x", offset)
	rep.Valid = true
	return rep
}

func MakeBytes() []byte {
	buf := make([]byte, 4)
	binary.LittleEndian.PutUint32(buf, CommonRomEntry)

	return buf
}

func (e EntryPoint) Print(depth int) {
	subDepth := depth + 1

	printer.PrintHdrGroupName("rom_entrypoint", depth)
	printer.PrintHdrBoolean("valid", e.Valid, subDepth)
	printer.PrintHdrString("raw", fmt.Sprintf("%#x", e.Raw), subDepth)
	printer.PrintHdrString("opcode", e.Opcode, subDepth)
}
