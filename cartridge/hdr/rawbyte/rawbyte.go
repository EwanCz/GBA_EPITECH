package rawbyte

import "cartridge/hdr/printer"

type ByteValue struct {
	Name  string
	Value byte
}

func Make(name string, value byte) ByteValue {
	return ByteValue{Name: name, Value: value}
}

func (b ByteValue) Print(depth int) {
	printer.PrintHdrHexa(b.Name, b.Value, depth)
}
