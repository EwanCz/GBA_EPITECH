package code

import "cartridge/hdr/printer"

type MakerCode struct {
	Code  string
	Maker string
}

var makers map[string]string = map[string]string{
	"01": "Nintendo",
	"69": "Electronic Arts",
}

func MakeMakerCode(code []byte) MakerCode {
	mc := MakerCode{Code: string(code)}

	mc.Maker = makers[mc.Code]
	return mc

}

func (m MakerCode) Print(depth int) {
	subDepth := depth + 1

	printer.PrintHdrGroupName("maker_code", depth)

	printer.PrintHdrString("code", m.Code, subDepth)
	printer.PrintHdrString("maker", m.Maker, subDepth)
}
