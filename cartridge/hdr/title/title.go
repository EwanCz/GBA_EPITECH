package title

import "cartridge/hdr/printer"

type GameTitle struct {
	Value string
}

func Make(title []byte) GameTitle {
	return GameTitle{Value: string(title)}
}

func (t GameTitle) Print(depth int) {
	printer.PrintHdrString("game_title", t.Value, depth)
}
