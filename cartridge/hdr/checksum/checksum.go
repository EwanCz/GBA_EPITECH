package checksum

import "cartridge/hdr/printer"

type CheckSum struct {
	Valid bool
	Rom   byte
	Out   byte
}

func Make(file []byte) CheckSum {
	cs := CheckSum{Valid: false, Rom: file[0xBD], Out: 0x00}
	var chk byte = 0
	var i byte

	for i = 0xa0; i < 0xbc; i++ {
		chk = chk - file[i]
	}
	cs.Out = (chk - 0x19) & 0xff
	cs.Valid = cs.Out == cs.Rom
	return cs
}

func (c CheckSum) Print(depth int) {
	subDepth := depth + 1

	printer.PrintHdrGroupName("checksum", depth)

	printer.PrintHdrBoolean("valid", c.Valid, subDepth)
	printer.PrintHdrHexa("rom", c.Rom, subDepth)
	printer.PrintHdrHexa("out", c.Out, subDepth)
}
