package gbaheader

type ByteValue struct {
	Name  string
	Value byte
}

func MakeByteValue(name string, value byte) ByteValue {
	return ByteValue{Name: name, Value: value}
}

func (b ByteValue) Print(depth int) {
	PrintHdrHexa(b.Name, b.Value, depth)
}
