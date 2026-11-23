package code

import (
	"cartridge/hdr/printer"
	"errors"
)

type GameCode struct {
	Abbrevation [2]byte
	Date        byte
	Language    byte
}

var dates map[byte]string = map[byte]string{
	'A': "2001..2003",
	'B': "2003",
	'F': "software emulated NES games",
	'K': "acceleration sensor",
	'P': "dot-code scanner",
	'R': "cartridge with rumble and z-axis gyro sensor",
	'U': "cartridge with RTC and solar sensor",
	'V': "cartridge with rumble",
}

var Languages map[byte]string = map[byte]string{
	'J': "Japan",
	'P': "Europe/Elsewhere",
	'F': "French",
	'S': "Spanish",
	'E': "USA/English",
	'D': "German",
	'I': "Italian",
}

func New() GameCode {
	return GameCode{Language: 'J', Date: 'B', Abbrevation: [2]byte{0x00, 0x00}}
}

func reverseLookup(m map[byte]string, value string) (byte, error) {
	for key, desc := range m {
		if desc == value {
			return key, nil
		}
	}
	return ' ', errors.New("value not found")
}

func (g *GameCode) ToBytes() []byte {
	out := []byte{g.Date}
	out = append(out, g.Abbrevation[:]...)
	out = append(out, g.Language)
	return out
}

func (g *GameCode) SetLang(lang string) {
	code, err := reverseLookup(Languages, lang)
	if err != nil {
		return
	}
	g.Language = code
}

func Make(code []byte) GameCode {
	if len(code) != 4 {
		return GameCode{}
	}
	return GameCode{Date: code[0], Abbrevation: [2]byte{code[1], code[2]}, Language: code[3]}
}

func (g *GameCode) Print(depth int) {
	subDepth := depth + 1

	printer.PrintHdrGroupName("game_code", depth)
	code := string(g.Date) + string(g.Abbrevation[:]) + string(g.Language)

	printer.PrintHdrString("code", code, subDepth)
	printer.PrintHdrString("date", dates[g.Date], subDepth)
	printer.PrintHdrString("language", Languages[g.Language], subDepth)
}
