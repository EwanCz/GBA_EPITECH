package reserved

import "cartridge/hdr/printer"

type Reserved struct {
	Valid bool
}

func Make(file []byte) Reserved {
	reserves := [][]byte{file[0xb5:][:7], file[0xbe:][:2]}

	for _, reserve := range reserves {
		for _, value := range reserve {
			if value != 0x00 {
				return Reserved{Valid: false}
			}
		}
	}
	return Reserved{Valid: true}
}

func (r Reserved) Print(depth int) {
	printer.PrintHdrBoolean("reserved", r.Valid, depth)
}
