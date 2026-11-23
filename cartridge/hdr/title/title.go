package title

import "cartridge/hdr/printer"

var Size int = 12

type GameTitle struct {
	Value string
}

func Make(title []byte) GameTitle {
	return GameTitle{Value: string(title)}
}

func (t *GameTitle) Print(depth int) {
	printer.PrintHdrString("game_title", t.Value, depth)
}

func (t *GameTitle) Gen() []byte {
	bytes := make([]byte, Size)
	valSize := len(t.Value)
	i := 0

	for ; i < Size && i < valSize; i++ {
		bytes[i] = t.Value[i]
	}

	for ; i < Size; i++ {
		bytes[i] = 0x00
	}

	return bytes

}
