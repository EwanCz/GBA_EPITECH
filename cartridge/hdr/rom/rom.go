package rom

import (
	"encoding/binary"
	"fmt"
)

const HeaderSize uint32 = 192
const Start uint32 = 0x08000000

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
