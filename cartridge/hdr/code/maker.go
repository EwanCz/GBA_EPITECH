package code

import (
	"cartridge/hdr/printer"
	"cartridge/utils"
)

type MakerCode struct {
	Code string
}

var Makers map[string]string = map[string]string{
	"01": "Nintendo",
	"69": "Electronic Arts",
}

func NewMC() MakerCode {
	code := "01"
	return MakerCode{Code: code}
}

func MakeMakerCode(code []byte) MakerCode {
	mc := MakerCode{Code: string(code)}

	return mc
}

func (m *MakerCode) ToBytes() []byte {
	return []byte(m.Code)
}

func (m *MakerCode) Set(maker string) error {
	code, err := utils.MapRevLookup(Makers, maker)
	if err != nil {
		return err
	}
	m.Code = code

	return nil
}

func (m MakerCode) Print(depth int) {
	subDepth := depth + 1

	printer.PrintHdrGroupName("maker_code", depth)

	printer.PrintHdrString("code", m.Code, subDepth)
	printer.PrintHdrString("maker", Makers[m.Code], subDepth)
}
