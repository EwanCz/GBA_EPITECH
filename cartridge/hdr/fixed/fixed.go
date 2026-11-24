package fixed

import "cartridge/hdr/printer"

var fixed byte = 0x96

type FixedValue struct {
	Valid bool
}

func Make(value byte) FixedValue {
	return FixedValue{Valid: value == fixed}
}

func MakeByte() byte { return fixed }

func (f FixedValue) Print(depth int) {
	printer.PrintHdrBoolean("fixed_value", f.Valid, depth)
}
