package gbaheader

const fixed byte = 0x96

type FixedValue struct {
	Valid bool
}

func MakeFixedValue(value byte) FixedValue {
	return FixedValue{Valid: value == fixed}
}

func MakeFixedByte() byte { return fixed }

func (f FixedValue) Print(depth int) {
	PrintHdrBoolean("fixed_value", f.Valid, depth)
}
