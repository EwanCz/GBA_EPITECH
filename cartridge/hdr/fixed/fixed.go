package fixed

import "cartridge/hdr/printer"

type FixedValue struct {
	Valid bool
}

func Make(value byte) FixedValue {
	return FixedValue{Valid: value == 0x96}
}

func (f FixedValue) Print(depth int) {
	printer.PrintHdrBoolean("fixed_value", f.Valid, depth)
}
